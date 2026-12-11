package list_product_scores

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"food_tinder/gen/serverhttp"
	"food_tinder/internal/dto"
	product_service "food_tinder/internal/service/product-service"
	"food_tinder/pkg/shortcut"
)

type ProductService interface {
	ListProductScores(ctx context.Context, productIDs []uuid.UUID) ([]dto.ProductScore, error)
}

type Handler struct {
	productService ProductService
	debug          bool
	maxProducts    int
}

func New(productService ProductService, debug bool, maxProducts int) *Handler {
	return &Handler{
		productService: productService,
		debug:          debug,
		maxProducts:    maxProducts,
	}
}

func (h *Handler) ListProductScores(
	ctx context.Context,
	request serverhttp.ListProductScoresRequestObject,
) (serverhttp.ListProductScoresResponseObject, error) {
	if request.Body == nil || len(request.Body.ProductIds) == 0 {
		return serverhttp.ListProductScores400JSONResponse{
			BadRequestJSONResponse: serverhttp.BadRequestJSONResponse(
				shortcut.NewErrorResponse(ctx, h.debug, shortcut.HTTPValidationErrorCode, shortcut.HTTPValidationErrorMessage, errors.New("product_ids must not be empty")),
			),
		}, nil
	}

	if len(request.Body.ProductIds) > h.maxProducts {
		return serverhttp.ListProductScores400JSONResponse{
			BadRequestJSONResponse: serverhttp.BadRequestJSONResponse(
				shortcut.NewErrorResponse(ctx, h.debug, shortcut.HTTPValidationErrorCode, shortcut.HTTPValidationErrorMessage, fmt.Errorf("product_ids exceeds maximum limit of %d", h.maxProducts)),
			),
		}, nil
	}

	scores, err := h.productService.ListProductScores(ctx, request.Body.ProductIds)

	switch {
	case errors.Is(err, nil):

	case errors.Is(err, product_service.ErrUnknownError):
		return serverhttp.ListProductScores500JSONResponse{
			InternalErrorJSONResponse: serverhttp.InternalErrorJSONResponse(
				shortcut.NewErrorResponse(ctx, h.debug, shortcut.HTTPServerErrorCode, shortcut.HTTPServerErrorMessage, err),
			),
		}, nil

	default:
		return serverhttp.ListProductScores500JSONResponse{
			InternalErrorJSONResponse: serverhttp.InternalErrorJSONResponse(
				shortcut.NewErrorResponse(ctx, h.debug, shortcut.HTTPServerErrorCode, shortcut.HTTPServerErrorMessage, err),
			),
		}, nil
	}

	products := make([]serverhttp.ProductScore, 0, len(scores))
	for _, score := range scores {
		products = append(products, serverhttp.ProductScore{
			Id:           score.ID,
			Name:         score.Name,
			Description:  score.Description,
			TotalVotes:   score.TotalVotes,
			Likes:        score.Likes,
			AverageScore: score.AverageScore,
		})
	}

	return serverhttp.ListProductScores200JSONResponse{
		Products: products,
	}, nil
}
