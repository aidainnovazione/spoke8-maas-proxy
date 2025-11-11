package middleware

import (
	"maas-proxy/internal/config"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"go.uber.org/zap"
)

func ApplyLoggerMiddleware(e *echo.Echo, logger *zap.Logger) {
	// set logger middleware
	e.Use(middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		Skipper: func(c echo.Context) bool {
			requestPath := c.Request().URL.Path
			for _, path := range config.GetConfig().Log.SkipPaths {
				if requestPath == path || requestPath == "" || strings.HasPrefix(requestPath, path) {
					return true
				}
			}
			return false
		},
		LogURI:    true,
		LogStatus: true,
		LogValuesFunc: func(c echo.Context, v middleware.RequestLoggerValues) error {
			user := ""
			if token, ok := c.Get("user").(*jwt.Token); ok {
				if claims, ok := token.Claims.(jwt.MapClaims); ok {
					if name, ok := claims["name"].(string); ok {
						user = name
					} else if sub, ok := claims["sub"].(string); ok {
						user = sub
					}
				}
			}

			logger.Info("request",
				zap.String("user", user),
				zap.String("URI", v.URI),
				zap.Int("status", v.Status),
			)
			return nil
		},
	}))
}
