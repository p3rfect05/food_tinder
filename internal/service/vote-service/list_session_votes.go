package vote_service

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"food_tinder/internal/dto"
)

func (s *Service) ListSessionVotes(ctx context.Context, sessionID uuid.UUID) ([]dto.Vote, error) {
	if err := s.sessionService.SessionExists(ctx, sessionID); err != nil {
		return nil, fmt.Errorf("ListSessionVotes check session | %w", err)
	}

	votes, err := s.storage.ListVotesBySession(ctx, sessionID)

	switch {
	case errors.Is(err, nil):

	default:
		return nil, fmt.Errorf("ListSessionVotes | %w | %w", ErrUnknownError, err)
	}

	return votes, nil
}
