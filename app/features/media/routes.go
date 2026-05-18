package media

import (
	"github.com/labstack/echo/v4"
	echoMiddleware "github.com/labstack/echo/v4/middleware"
)

func RegisterRoutes(g *echo.Group, h *Handler) {
	g.POST("/upload", h.Upload, echoMiddleware.BodyLimit("20M"))
	g.GET("/:id", h.Get)
}
