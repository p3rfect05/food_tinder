package postgres

import (
	"context"
	"fmt"

	"github.com/Masterminds/squirrel"
	"github.com/google/uuid"
	"go.uber.org/zap"

	"food_tinder/internal/dto"
	"food_tinder/pkg/logger"
)

// UpsertProducts inserts new products or refreshes name and description for existing ones
// without modifying accumulated total_votes and likes counters.
func (s *Storage) UpsertProducts(ctx context.Context, products []dto.Product) error {
	if len(products) == 0 {
		return nil
	}

	l := logger.FromContext(ctx)

	builder := s.queryBuilder.
		Insert("products").
		Columns("id", "name", "description")

	// Deduplicate product IDs because PostgreSQL's ON CONFLICT DO UPDATE fails if
	// the same conflict key appears more than once in a single INSERT batch.
	seen := make(map[uuid.UUID]struct{}, len(products))
	for _, p := range products {
		if _, exists := seen[p.ID]; exists {
			continue
		}
		seen[p.ID] = struct{}{}

		builder = builder.Values(p.ID, p.Name, p.Description)
	}

	query, args, err := builder.
		Suffix("ON CONFLICT (id) DO UPDATE SET name = EXCLUDED.name, description = EXCLUDED.description").
		ToSql()
	if err != nil {
		l.Error("UpsertProducts query build error", zap.Error(err))

		return fmt.Errorf("UpsertProducts query build | %w", err)
	}

	if _, err = s.pgxPool.Exec(ctx, query, args...); err != nil {
		l.Error("UpsertProducts exec error", zap.Error(err))

		return fmt.Errorf("UpsertProducts exec | %w", err)
	}

	return nil
}

// ListProductScores fetches aggregated vote counts and average score (likes / total_votes)
// for the requested product IDs, returning 0.0 when a product has no votes yet.
func (s *Storage) ListProductScores(ctx context.Context, productIDs []uuid.UUID) ([]dto.ProductScore, error) {
	l := logger.FromContext(ctx)

	query, args, err := s.queryBuilder.
		Select(
			"id",
			"name",
			"description",
			"total_votes",
			"likes",
			// Guard against division by zero for products with no votes yet.
			"CASE WHEN total_votes > 0 THEN likes::double precision / total_votes ELSE 0 END AS average_score",
		).
		From("products").
		Where(squirrel.Expr("id = ANY(?::uuid[])", productIDs)).
		OrderBy("average_score DESC", "total_votes DESC", "id ASC").
		ToSql()
	if err != nil {
		l.Error("ListProductScores query build error", zap.Error(err))

		return nil, fmt.Errorf("ListProductScores query build | %w", err)
	}

	rows, err := s.pgxPool.Query(ctx, query, args...)
	if err != nil {
		l.Error("ListProductScores query error", zap.Error(err))

		return nil, fmt.Errorf("ListProductScores query | %w", err)
	}
	defer rows.Close()

	scores := make([]dto.ProductScore, 0, len(productIDs))

	for rows.Next() {
		var score dto.ProductScore

		if err = rows.Scan(
			&score.ID,
			&score.Name,
			&score.Description,
			&score.TotalVotes,
			&score.Likes,
			&score.AverageScore,
		); err != nil {
			l.Error("ListProductScores scan error", zap.Error(err))

			return nil, fmt.Errorf("ListProductScores scan | %w", err)
		}

		scores = append(scores, score)
	}

	if err = rows.Err(); err != nil {
		l.Error("ListProductScores rows error", zap.Error(err))

		return nil, fmt.Errorf("ListProductScores rows | %w", err)
	}

	return scores, nil
}
