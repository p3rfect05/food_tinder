package shortcut

import (
	"context"

	"go.uber.org/zap"

	"food_tinder/gen/serverhttp"
	"food_tinder/pkg/logger"
)

const (
	HTTPServerErrorCode        = "INTERNAL_ERROR"
	HTTPServerErrorMessage     = "internal server error"
	HTTPValidationErrorCode    = "VALIDATION_ERROR"
	HTTPValidationErrorMessage = "invalid request data"
	HTTPUnauthorizedCode       = "UNAUTHORIZED"
	HTTPUnauthorizedMessage    = "not authenticated"
	HTTPNotFoundCode           = "NOT_FOUND"
	HTTPNotFoundMessage        = "resource not found"
	HTTPConflictCode           = "CONFLICT"
	HTTPConflictMessage        = "data conflict occurred"
)

func NewErrorResponse(ctx context.Context, debug bool, code, message string, err error) serverhttp.ErrorResponse {
	resp := serverhttp.ErrorResponse{
		Code:    code,
		Message: message,
	}

	if err != nil {
		logger.FromContext(ctx).Error(
			"http error",
			zap.String("reason", err.Error()),
			zap.String("errCode", code),
		)

		if debug {
			debugMsg := err.Error()
			resp.DebugMessage = &debugMsg
		}
	}

	return resp
}
