package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/Masterminds/squirrel"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"

	"food_tinder/internal/dto"
	"food_tinder/internal/repository"
	"food_tinder/pkg/logger"
)

func (s *Storage) CreateSession(ctx context.Context, sessionID uuid.UUID) (dto.Session, error) {
	l := logger.FromContext(ctx)

	query, args, err := s.queryBuilder.
		Insert("sessions").
		Columns("session_id").
		Values(sessionID).
		Suffix("RETURNING session_id, created_at").
		ToSql()
	if err != nil {
		l.Error("CreateSession query build error", zap.Error(err))

		return dto.Session{}, fmt.Errorf("CreateSession query build | %w", err)
	}

	var session dto.Session

	err = s.pgxPool.QueryRow(ctx, query, args...).Scan(
		&session.SessionID,
		&session.CreatedAt,
	)

	switch {
	case errors.Is(err, nil):

	case isIntegrityViolation(err):
		return dto.Session{}, fmt.Errorf("CreateSession scan | %w | %w", repository.ErrConstraint, err)

	default:
		l.Error("CreateSession scan error", zap.Error(err))

		return dto.Session{}, fmt.Errorf("CreateSession scan | %w", err)
	}

	return session, nil
}

func (s *Storage) SessionExists(ctx context.Context, sessionID uuid.UUID) error {
	l := logger.FromContext(ctx)

	query, args, err := s.queryBuilder.
		Select("session_id").
		From("sessions").
		Where(squirrel.Eq{"session_id": sessionID}).
		ToSql()
	if err != nil {
		l.Error("SessionExists query build error", zap.Error(err))

		return fmt.Errorf("SessionExists query build | %w", err)
	}

	var id uuid.UUID

	err = s.pgxPool.QueryRow(ctx, query, args...).Scan(&id)

	switch {
	case errors.Is(err, nil):
		return nil

	case errors.Is(err, pgx.ErrNoRows):
		return fmt.Errorf("SessionExists scan | %w | %w", repository.ErrRecordNotFound, err)

	default:
		l.Error("SessionExists scan error", zap.Error(err))

		return fmt.Errorf("SessionExists scan | %w", err)
	}
}
