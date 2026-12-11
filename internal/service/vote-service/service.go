package vote_service

import (
	"context"

	"github.com/google/uuid"

	"food_tinder/internal/dto"
)

type VoteStorage interface {
	UpsertVote(ctx context.Context, input dto.UpsertVoteInput) (dto.Vote, error)
	ListVotesBySession(ctx context.Context, sessionID uuid.UUID) ([]dto.Vote, error)
}

type SessionService interface {
	SessionExists(ctx context.Context, sessionID uuid.UUID) error
}

type Service struct {
	storage        VoteStorage
	sessionService SessionService
}

func New(storage VoteStorage, sessionService SessionService) *Service {
	return &Service{
		storage:        storage,
		sessionService: sessionService,
	}
}
