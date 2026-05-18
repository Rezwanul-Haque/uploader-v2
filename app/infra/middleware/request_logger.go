package middleware

import (
	"time"

	"uploader/app/shared/ports"
	"uploader/app/shared/response"

	"github.com/labstack/echo/v4"
)

func RequestLogger(logger ports.Logger) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			start := time.Now()
			chainErr := next(c)

			status := c.Response().Status
			fields := []any{
				"method", c.Request().Method,
				"path", c.Request().URL.Path,
				"status", status,
				"duration", time.Since(start).String(),
				"ip", c.RealIP(),
			}

			if status >= 500 {
				origErr, _ := c.Get(response.ErrorKey).(error)
				logger.Error("request", origErr, fields...)
			} else {
				logger.Info("request", fields...)
			}

			return chainErr
		}
	}
}
