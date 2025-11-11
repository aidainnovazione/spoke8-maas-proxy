package middleware

import (
	"fmt"
	"net/url"
	"regexp"

	"maas-proxy/internal/config"
	"maas-proxy/internal/dtos"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"go.uber.org/zap"
)

//write a function that receie

func ApplyMultiRevProxyMiddleware(e *echo.Echo, conf map[string]config.ClientConfig, logger *zap.Logger) {
	for _, clientConfig := range conf {
		ApplyRevProxyMiddleware(e, clientConfig, logger)
	}
}

func ApplyRevProxyMiddleware(e *echo.Echo, conf config.ClientConfig, logger *zap.Logger) {

	// Validate path prefix
	if !regexp.MustCompile(`^/`).MatchString(conf.PathPrefix) {
		logger.Sugar().Fatal("Path prefix must start with '/'")
	}

	// Parse the target URL
	target, err := url.Parse(conf.Url)
	if err != nil {
		logger.Sugar().Fatalf("Error parsing URL: %s", err.Error())
	}

	pathPrefix := conf.PathPrefix
	regExPathPrefix := fmt.Sprintf("^%s/*", regexp.QuoteMeta(pathPrefix))

	// Set up the proxy middleware
	e.Group(pathPrefix, middleware.ProxyWithConfig(
		middleware.ProxyConfig{
			ErrorHandler: func(c echo.Context, e error) error {
				logger.Sugar().Errorf("Error: %s", e.Error())
				return c.JSON(500, dtos.Error{
					Code:    500,
					Message: "Internal Server Error",
				})
			},
			Balancer: middleware.NewRoundRobinBalancer(
				[]*middleware.ProxyTarget{
					{
						URL: target,
					},
				},
			),
			Rewrite: map[string]string{
				regExPathPrefix: "/$1",
			},
		},
	))
}
