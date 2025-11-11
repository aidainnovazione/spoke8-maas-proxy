package middleware

import (
	"strings"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func SkipUrls(urls []string) middleware.Skipper {
	return func(c echo.Context) bool {
		for _, url := range urls {
			path := c.Request().URL.Path

			if path == url || path == "" || strings.HasPrefix(path, url) {
				return true
			}
		}
		return false
	}
}
