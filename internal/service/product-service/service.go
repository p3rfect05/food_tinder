package product_service

import (
	"context"

	"github.com/google/uuid"

	"food_tinder/internal/dto"
)

type ProductStorage interface {
	ListProductScores(ctx context.Context, productIDs []uuid.UUID) ([]dto.ProductScore, error)
}

type Service struct {
	storage ProductStorage
}

func New(storage ProductStorage) *Service {
	return &Service{storage: storage}
}
