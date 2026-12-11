package session_service

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"food_tinder/internal/dto"
	"food_tinder/internal/repository"
)

func (s *Service) CreateSession(ctx context.Context) (dto.Session, error) {
	sessionID, err := uuid.NewRandom()
	if err != nil {
		return dto.Session{}, fmt.Errorf("CreateSession generate uuid | %w | %w", ErrUnknownError, err)
	}

	session, err := s.storage.CreateSession(ctx, sessionID)

	switch {
	case errors.Is(err, nil):

	case errors.Is(err, repository.ErrConstraint):
		return dto.Session{}, fmt.Errorf("CreateSession | %w | %w", ErrConstraint, err)

	default:
		return dto.Session{}, fmt.Errorf("CreateSession | %w | %w", ErrUnknownError, err)
	}

	return session, nil
}
