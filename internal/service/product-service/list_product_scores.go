package product_service

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"food_tinder/internal/dto"
)

func (s *Service) ListProductScores(ctx context.Context, productIDs []uuid.UUID) ([]dto.ProductScore, error) {
	scores, err := s.storage.ListProductScores(ctx, productIDs)

	switch {
	case errors.Is(err, nil):

	default:
		return nil, fmt.Errorf("ListProductScores | %w | %w", ErrUnknownError, err)
	}

	return scores, nil
}
