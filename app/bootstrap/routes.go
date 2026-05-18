package bootstrap

import (
	"net/http"

	"github.com/labstack/echo/v4"
	echoSwagger "github.com/swaggo/echo-swagger"

	"uploader/app/features/media"
	_ "uploader/docs/swagger"
)

func RegisterRoutes(e *echo.Echo, c *Container) {
	e.GET("/docs", func(c echo.Context) error {
		return c.Redirect(http.StatusMovedPermanently, "/docs/index.html")
	})
	e.GET("/docs/*", echoSwagger.WrapHandler)
	e.GET("/health", c.HealthHandler.Check)

	v1 := e.Group("/api/v1")
	media.RegisterRoutes(v1.Group("/media"), c.MediaHandler)
}
