package session_service

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"food_tinder/internal/repository"
)

func (s *Service) SessionExists(ctx context.Context, sessionID uuid.UUID) error {
	err := s.storage.SessionExists(ctx, sessionID)

	switch {
	case errors.Is(err, nil):

	case errors.Is(err, repository.ErrRecordNotFound):
		return fmt.Errorf("SessionExists | %w | %w", ErrNotAuthenticated, err)

	default:
		return fmt.Errorf("SessionExists | %w | %w", ErrUnknownError, err)
	}

	return nil
}
