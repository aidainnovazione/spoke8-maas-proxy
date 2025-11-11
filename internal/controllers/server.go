package controllers

import (
	"fmt"
	"maas-proxy/internal/config"
	"maas-proxy/internal/middleware"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/labstack/echo/v4"
	echoMiddleware "github.com/labstack/echo/v4/middleware"
	"go.uber.org/zap"
)

type Server struct {
	Version string
	e       *echo.Echo
	logger  *zap.Logger
}

func NewServer(version string, e *echo.Echo, logger *zap.Logger) *Server {
	return &Server{
		Version: version,
		e:       e,
		logger:  logger,
	}
}

func (server *Server) Start() error {
	return server.e.Start(fmt.Sprintf("%s:%d", config.GetConfig().Service.Host, config.GetConfig().Service.Port))
}

func (server *Server) LoadRoutes() error {
	server.setupRoutes()
	server.setupMiddleware()
	return nil
}

func (server *Server) setupMiddleware() {
	allowedOrigins := config.GetConfig().Service.AllowedOrigins

	server.e.Use(
		echoMiddleware.CORSWithConfig(echoMiddleware.CORSConfig{
			AllowOrigins:     allowedOrigins,
			AllowMethods:     []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodOptions},
			AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
			AllowCredentials: true,
		}),
		echoMiddleware.Recover(),
	)

	// Serve static resources from the configured path
	middleware.ApplyStaticMiddleware(server.e, http.Dir(config.GetConfig().Service.StaticResourcesPath))

	// Apply logger middleware for user activity tracking

	skipUrls := buildSkipUrlsList()

	middleware.ApplyAuthMiddleware(server.e, server.logger, config.GetConfig().Authentication, skipUrls)
	middleware.ApplyLoggerMiddleware(server.e, server.logger)

	middleware.ApplyMultiRevProxyMiddleware(server.e, config.GetConfig().Clients, server.logger)
}

func buildSkipUrlsList() []string {
	skipUrls := config.GetConfig().Service.SkipUrls

	for _, clientConfig := range config.GetConfig().Clients {
		if clientConfig.Authentication {
			skipUrls = append(skipUrls, clientConfig.SkipPaths...)
		} else {
			skipUrls = append(skipUrls, clientConfig.PathPrefix)
		}
	}
	return skipUrls
}

func (server *Server) setupRoutes() {
	r := server.e.Group("/api")
	r.GET("/health", HealthCheckController(server.Version))
	r.GET("/config", GetConfigController())

	r.GET("/assets/:filename", func(c echo.Context) error {
		filename := c.Param("filename")
		filename = strings.Trim(filename, "\" ")

		if !strings.HasSuffix(filename, ".svg") && !strings.HasSuffix(filename, ".png") {
			return c.NoContent(http.StatusBadRequest)
		}

		workDir, err := os.Getwd()
		if err != nil {
			server.logger.Error("Failed to get working directory", zap.Error(err))
			return c.NoContent(http.StatusInternalServerError)
		}
		fullPath := filepath.Join(workDir, "assets", filename)

		if _, err := os.Stat(fullPath); os.IsNotExist(err) {
			server.logger.Warn("Asset not found", zap.String("path", fullPath))
			return c.NoContent(http.StatusNotFound)
		}

		return c.File(fullPath)
	})

	// User endpoints
	userGroup := r.Group("/user")
	userGroup.GET("/info", GetUserInfoController())
	userGroup.POST("/update", UpdateProfileController())
	userGroup.POST("/change-password", ChangePasswordController())
}
