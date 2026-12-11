package list_session_votes

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"food_tinder/gen/serverhttp"
	"food_tinder/internal/dto"
	session_service "food_tinder/internal/service/session-service"
	vote_service "food_tinder/internal/service/vote-service"
	"food_tinder/pkg/shortcut"
)

type VoteService interface {
	ListSessionVotes(ctx context.Context, sessionID uuid.UUID) ([]dto.Vote, error)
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

func (h *Handler) ListSessionVotes(
	ctx context.Context,
	request serverhttp.ListSessionVotesRequestObject,
) (serverhttp.ListSessionVotesResponseObject, error) {
	votes, err := h.voteService.ListSessionVotes(ctx, request.Params.XSessionID)

	switch {
	case errors.Is(err, nil):

	case errors.Is(err, session_service.ErrNotAuthenticated):
		return serverhttp.ListSessionVotes401JSONResponse{
			UnauthorizedJSONResponse: serverhttp.UnauthorizedJSONResponse(
				shortcut.NewErrorResponse(ctx, h.debug, shortcut.HTTPUnauthorizedCode, shortcut.HTTPUnauthorizedMessage, err),
			),
		}, nil

	case errors.Is(err, vote_service.ErrUnknownError):
		return serverhttp.ListSessionVotes500JSONResponse{
			InternalErrorJSONResponse: serverhttp.InternalErrorJSONResponse(
				shortcut.NewErrorResponse(ctx, h.debug, shortcut.HTTPServerErrorCode, shortcut.HTTPServerErrorMessage, err),
			),
		}, nil

	default:
		return serverhttp.ListSessionVotes500JSONResponse{
			InternalErrorJSONResponse: serverhttp.InternalErrorJSONResponse(
				shortcut.NewErrorResponse(ctx, h.debug, shortcut.HTTPServerErrorCode, shortcut.HTTPServerErrorMessage, err),
			),
		}, nil
	}

	items := make([]serverhttp.SessionVoteItem, 0, len(votes))
	for _, vote := range votes {
		items = append(items, serverhttp.SessionVoteItem{
			ProductId: vote.ProductID,
			IsLike:    vote.IsLike,
		})
	}

	return serverhttp.ListSessionVotes200JSONResponse{
		SessionId: request.Params.XSessionID,
		Votes:     items,
	}, nil
}
