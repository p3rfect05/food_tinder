package shortcut

import (
	"context"

	"go.uber.org/zap"

	"food_tinder/gen/serverhttp"
	"food_tinder/pkg/logger"
)

const (
	HTTPServerErrorCode        = "serverError"
	HTTPServerErrorMessage     = "internal server error"
	HTTPValidationErrorCode    = "validationError"
	HTTPValidationErrorMessage = "invalid request data"
	HTTPUnauthorizedCode       = "unauthorized"
	HTTPUnauthorizedMessage    = "not authenticated"
	HTTPNotFoundCode           = "not found"
	HTTPNotFoundMessage        = "resource not found"
	HTTPConflictCode           = "conflict"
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
