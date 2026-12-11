package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/Masterminds/squirrel"
	"github.com/google/uuid"
	"go.uber.org/zap"

	"food_tinder/internal/dto"
	"food_tinder/internal/repository"
	"food_tinder/pkg/logger"
)

// upsertVoteQuery atomically upserts a session's vote and updates aggregated
// counters in products within a single statement:
//   - New vote: inserts into votes (xmax = 0 => inserted = true), increments total_votes by 1
//     and likes by 1 (like) or 0 (dislike).
//   - Changed vote (like <-> dislike): updates votes (xmax != 0 => inserted = false),
//     leaves total_votes unchanged, and adjusts likes by +1 (false -> true) or -1 (true -> false).
//   - Repeated identical vote: filtered out by WHERE votes.is_like <> EXCLUDED.is_like,
//     so upserted_vote returns 0 rows and products is not modified.
const upsertVoteQuery = `
WITH upserted_vote AS (
	INSERT INTO votes (session_id, product_id, is_like)
	VALUES ($1::uuid, $2::uuid, $3::boolean)
	ON CONFLICT (session_id, product_id) DO UPDATE
	SET is_like = EXCLUDED.is_like
	-- Skip no-op updates so identical repeat votes emit 0 rows and do not touch products counters.
	WHERE votes.is_like <> EXCLUDED.is_like
	-- In PostgreSQL, xmax = 0 marks a freshly inserted tuple; non-zero xmax marks an updated tuple.
	RETURNING product_id, is_like, (xmax = 0) AS inserted
)
UPDATE products p
SET
	-- Increment total_votes only when a brand-new vote was inserted; vote flips keep total_votes unchanged.
	total_votes = p.total_votes + CASE WHEN uv.inserted THEN 1 ELSE 0 END,
	likes = p.likes + CASE
		-- New vote: +1 for like (true::int = 1), +0 for dislike (false::int = 0).
		WHEN uv.inserted THEN uv.is_like::int
		-- Existing vote changed and new value is true => old value was false (dislike -> like): +1.
		WHEN uv.is_like THEN 1
		-- Existing vote changed and new value is false => old value was true (like -> dislike): -1.
		ELSE -1
	END
FROM upserted_vote uv
WHERE p.id = uv.product_id
`

// UpsertVote stores or updates a vote and updates the product's aggregated counters.
// Returns repository.ErrRecordNotFound if the referenced product (or session) does not exist.
func (s *Storage) UpsertVote(ctx context.Context, input dto.UpsertVoteInput) (dto.Vote, error) {
	l := logger.FromContext(ctx)

	_, err := s.pgxPool.Exec(
		ctx,
		upsertVoteQuery,
		input.SessionID,
		input.ProductID,
		input.IsLike,
	)

	switch {
	case errors.Is(err, nil):

	case isForeignKeyViolation(err):
		return dto.Vote{}, fmt.Errorf("UpsertVote exec | %w | %w", repository.ErrRecordNotFound, err)

	case isIntegrityViolation(err):
		return dto.Vote{}, fmt.Errorf("UpsertVote exec | %w | %w", repository.ErrConstraint, err)

	default:
		l.Error("UpsertVote exec error", zap.Error(err))

		return dto.Vote{}, fmt.Errorf("UpsertVote exec | %w", err)
	}

	return dto.Vote{
		SessionID: input.SessionID,
		ProductID: input.ProductID,
		IsLike:    input.IsLike,
	}, nil
}

func (s *Storage) ListVotesBySession(ctx context.Context, sessionID uuid.UUID) ([]dto.Vote, error) {
	l := logger.FromContext(ctx)

	query, args, err := s.queryBuilder.
		Select("session_id", "product_id", "is_like").
		From("votes").
		Where(squirrel.Eq{"session_id": sessionID}).
		OrderBy("product_id ASC").
		ToSql()
	if err != nil {
		l.Error("ListVotesBySession query build error", zap.Error(err))

		return nil, fmt.Errorf("ListVotesBySession query build | %w", err)
	}

	rows, err := s.pgxPool.Query(ctx, query, args...)
	if err != nil {
		l.Error("ListVotesBySession query error", zap.Error(err))

		return nil, fmt.Errorf("ListVotesBySession query | %w", err)
	}
	defer rows.Close()

	votes := make([]dto.Vote, 0)

	for rows.Next() {
		var vote dto.Vote

		if err = rows.Scan(&vote.SessionID, &vote.ProductID, &vote.IsLike); err != nil {
			l.Error("ListVotesBySession scan error", zap.Error(err))

			return nil, fmt.Errorf("ListVotesBySession scan | %w", err)
		}

		votes = append(votes, vote)
	}

	if err = rows.Err(); err != nil {
		l.Error("ListVotesBySession rows error", zap.Error(err))

		return nil, fmt.Errorf("ListVotesBySession rows | %w", err)
	}

	return votes, nil
}
