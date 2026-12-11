package vote_service

import (
	"context"
	"errors"
	"fmt"

	"food_tinder/internal/dto"
	"food_tinder/internal/repository"
)

func (s *Service) UpsertVote(ctx context.Context, input dto.UpsertVoteInput) (dto.Vote, error) {
	if err := s.sessionService.SessionExists(ctx, input.SessionID); err != nil {
		return dto.Vote{}, fmt.Errorf("UpsertVote check session | %w", err)
	}

	vote, err := s.storage.UpsertVote(ctx, input)

	switch {
	case errors.Is(err, nil):

	case errors.Is(err, repository.ErrRecordNotFound):
		return dto.Vote{}, fmt.Errorf("UpsertVote | %w | %w", ErrRecordNotFound, err)

	case errors.Is(err, repository.ErrConstraint):
		return dto.Vote{}, fmt.Errorf("UpsertVote | %w | %w", ErrConstraint, err)

	default:
		return dto.Vote{}, fmt.Errorf("UpsertVote | %w | %w", ErrUnknownError, err)
	}

	return vote, nil
}
