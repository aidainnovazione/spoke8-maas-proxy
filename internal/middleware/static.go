package middleware

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func ApplyStaticMiddleware(e *echo.Echo, staticFS http.FileSystem) {
	// Serve static files using the provided FileSystem
	e.Use(middleware.StaticWithConfig(
		middleware.StaticConfig{
			Filesystem: staticFS,
			HTML5:      true,
		},
	))
}
