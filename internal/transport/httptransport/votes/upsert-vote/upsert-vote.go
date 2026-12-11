package upsert_vote

import (
	"context"
	"errors"

	"food_tinder/gen/serverhttp"
	"food_tinder/internal/dto"
	session_service "food_tinder/internal/service/session-service"
	vote_service "food_tinder/internal/service/vote-service"
	"food_tinder/pkg/shortcut"
)

type VoteService interface {
	UpsertVote(ctx context.Context, input dto.UpsertVoteInput) (dto.Vote, error)
}

type Handler struct {
	voteService VoteService
	debug       bool
}

func New(voteService VoteService, debug bool) *Handler {
	return &Handler{
		voteService: voteService,
		debug:       debug,
	}
}

func (h *Handler) UpsertVote(
	ctx context.Context,
	request serverhttp.UpsertVoteRequestObject,
) (serverhttp.UpsertVoteResponseObject, error) {
	if request.Body == nil {
		return serverhttp.UpsertVote400JSONResponse{
			BadRequestJSONResponse: serverhttp.BadRequestJSONResponse(
				shortcut.NewErrorResponse(ctx, h.debug, shortcut.HTTPValidationErrorCode, shortcut.HTTPValidationErrorMessage, errors.New("request body is required")),
			),
		}, nil
	}

	vote, err := h.voteService.UpsertVote(ctx, dto.UpsertVoteInput{
		SessionID: request.Params.XSessionID,
		ProductID: request.ProductId,
		IsLike:    request.Body.IsLike,
	})

	switch {
	case errors.Is(err, nil):

	case errors.Is(err, session_service.ErrNotAuthenticated):
		return serverhttp.UpsertVote401JSONResponse{
			UnauthorizedJSONResponse: serverhttp.UnauthorizedJSONResponse(
				shortcut.NewErrorResponse(ctx, h.debug, shortcut.HTTPUnauthorizedCode, shortcut.HTTPUnauthorizedMessage, err),
			),
		}, nil

	case errors.Is(err, vote_service.ErrRecordNotFound):
		return serverhttp.UpsertVote404JSONResponse{
			NotFoundJSONResponse: serverhttp.NotFoundJSONResponse(
				shortcut.NewErrorResponse(ctx, h.debug, shortcut.HTTPNotFoundCode, shortcut.HTTPNotFoundMessage, err),
			),
		}, nil

	case errors.Is(err, vote_service.ErrUnknownError):
		return serverhttp.UpsertVote500JSONResponse{
			InternalErrorJSONResponse: serverhttp.InternalErrorJSONResponse(
				shortcut.NewErrorResponse(ctx, h.debug, shortcut.HTTPServerErrorCode, shortcut.HTTPServerErrorMessage, err),
			),
		}, nil

	default:
		return serverhttp.UpsertVote500JSONResponse{
			InternalErrorJSONResponse: serverhttp.InternalErrorJSONResponse(
				shortcut.NewErrorResponse(ctx, h.debug, shortcut.HTTPServerErrorCode, shortcut.HTTPServerErrorMessage, err),
			),
		}, nil
	}

	return serverhttp.UpsertVote200JSONResponse{
		SessionId: vote.SessionID,
		ProductId: vote.ProductID,
		IsLike:    vote.IsLike,
	}, nil
}
