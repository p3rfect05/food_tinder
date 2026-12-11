package middleware

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"

	"food_tinder/gen/serverhttp"
	"food_tinder/pkg/logger"
	"food_tinder/pkg/shortcut"
)

func ZapLogger(serviceName string, l *zap.Logger) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			startTime := time.Now()

			reqLogger := l.With(
				zap.String("method", c.Request().Method),
				zap.String("request_uri", c.Request().URL.RequestURI()),
				zap.String("ip", c.RealIP()),
				zap.String("component", serviceName),
			)
			if reqID := c.Request().Header.Get(echo.HeaderXRequestID); reqID != "" {
				reqLogger = reqLogger.With(zap.String("x-request-id", reqID))
			}

			logger.NewEchoContext(c, reqLogger)

			err := next(c)

			statusCode := c.Response().Status
			if errors.Is(c.Request().Context().Err(), context.Canceled) {
				statusCode = 499
			} else if err != nil {
				if he, ok := errors.AsType[*echo.HTTPError](err); ok {
					statusCode = he.Code
				} else {
					statusCode = http.StatusInternalServerError
				}
			}

			logFields := []zap.Field{
				zap.Error(err),
				zap.Int("status_code", statusCode),
				zap.Duration("duration", time.Since(startTime)),
			}

			if statusCode >= http.StatusInternalServerError {
				reqLogger.Error("request", logFields...)
			} else {
				reqLogger.Info("request", logFields...)
			}

			return err
		}
	}
}

func HTTPErrorHandler(err error, c echo.Context) {
	// Headers and status code are already sent to the client, so we cannot write another error response.
	if c.Response().Committed {
		return
	}

	statusCode := http.StatusInternalServerError
	message := shortcut.HTTPServerErrorMessage

	if he, ok := errors.AsType[*echo.HTTPError](err); ok {
		statusCode = he.Code
		message = fmt.Sprint(he.Message)
	}

	code := shortcut.HTTPServerErrorCode
	switch statusCode {
	case http.StatusBadRequest:
		code = shortcut.HTTPValidationErrorCode
	case http.StatusUnauthorized:
		code = shortcut.HTTPUnauthorizedCode
	case http.StatusNotFound:
		code = shortcut.HTTPNotFoundCode
	}

	resp := serverhttp.ErrorResponse{
		Code:    code,
		Message: message,
	}
	if c.Echo().Debug {
		debugMsg := err.Error()
		resp.DebugMessage = &debugMsg
	}

	if writeErr := c.JSON(statusCode, resp); writeErr != nil {
		logger.FromEchoContext(c).Error("write error response", zap.Error(writeErr))
	}
}
