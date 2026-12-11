package session_service

import (
	"context"

	"github.com/google/uuid"

	"food_tinder/internal/dto"
)

type SessionStorage interface {
	CreateSession(ctx context.Context, sessionID uuid.UUID) (dto.Session, error)
	SessionExists(ctx context.Context, sessionID uuid.UUID) error
}

type Service struct {
	storage SessionStorage
}

func New(storage SessionStorage) *Service {
	return &Service{storage: storage}
}
