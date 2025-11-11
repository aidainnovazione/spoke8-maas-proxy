package middleware

import (
	"context"
	"maas-proxy/internal/config"
	"maas-proxy/internal/dtos"
	"net/http"

	"github.com/MicahParks/keyfunc/v3"
	echojwt "github.com/labstack/echo-jwt/v4"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

func ApplyAuthMiddleware(e *echo.Echo, logger *zap.Logger, oauthConf config.Authentication, skipUrls []string) {
	if !oauthConf.OAuth2.Enable {
		return
	}
	k, err := keyfunc.NewDefaultCtx(context.Background(), []string{oauthConf.OAuth2.JwksUrl})
	if err != nil {
		logger.Sugar().Fatalf("Failed to create a keyfunc.Keyfunc from the server's URL.\nError: %s", err)
	}

	e.Use(echojwt.WithConfig(echojwt.Config{
		Skipper: SkipUrls(skipUrls),
		KeyFunc: k.Keyfunc,
		ErrorHandler: func(c echo.Context, err error) error {
			return c.JSON(http.StatusUnauthorized, dtos.Error{
				Code:    http.StatusUnauthorized,
				Message: "Unauthorized",
			})
		},
	}))
}
