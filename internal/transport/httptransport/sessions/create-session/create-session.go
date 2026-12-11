package create_session

import (
	"context"
	"errors"

	"food_tinder/gen/serverhttp"
	"food_tinder/internal/dto"
	session_service "food_tinder/internal/service/session-service"
	"food_tinder/pkg/shortcut"
)

type SessionService interface {
	CreateSession(ctx context.Context) (dto.Session, error)
}

type Handler struct {
	sessionService SessionService
	debug          bool
}

func New(sessionService SessionService, debug bool) *Handler {
	return &Handler{
		sessionService: sessionService,
		debug:          debug,
	}
}

func (h *Handler) CreateSession(
	ctx context.Context,
	_ serverhttp.CreateSessionRequestObject,
) (serverhttp.CreateSessionResponseObject, error) {
	session, err := h.sessionService.CreateSession(ctx)

	switch {
	case errors.Is(err, nil):

	case errors.Is(err, session_service.ErrUnknownError):
		return serverhttp.CreateSession500JSONResponse{
			InternalErrorJSONResponse: serverhttp.InternalErrorJSONResponse(
				shortcut.NewErrorResponse(ctx, h.debug, shortcut.HTTPServerErrorCode, shortcut.HTTPServerErrorMessage, err),
			),
		}, nil

	default:
		return serverhttp.CreateSession500JSONResponse{
			InternalErrorJSONResponse: serverhttp.InternalErrorJSONResponse(
				shortcut.NewErrorResponse(ctx, h.debug, shortcut.HTTPServerErrorCode, shortcut.HTTPServerErrorMessage, err),
			),
		}, nil
	}

	return serverhttp.CreateSession201JSONResponse{
		SessionId: session.SessionID,
		CreatedAt: session.CreatedAt,
	}, nil
}
