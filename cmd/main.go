package main

import (
	"maas-proxy/internal/config"
	"maas-proxy/internal/controllers"
	"maas-proxy/pkg/casdoor"
	"maas-proxy/pkg/logger"

	"log"

	"github.com/labstack/echo/v4"

	"go.uber.org/zap"
)

// Version is the version of the application
// This value is set at build time using ldflags
var Version = "0.0.0"

func init() {
	err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Load config failed. Error:%v\n", err)
	}
}

func main() {
	casdoor.InitCasdoor(casdoor.CasdoorConfig{
		CasdoorEndpoint: config.GetConfig().Authentication.OAuth2.Issuer,
		ClientID:        config.GetConfig().Authentication.OAuth2.ClientId,
		ClientSecret:    config.GetConfig().Authentication.OAuth2.ClientSecret,
		CasdoorOrgName:  config.GetConfig().Authentication.OAuth2.Organization,
		ApplicationName: config.GetConfig().Authentication.OAuth2.ApplicationName,
	})

	logger, err := logger.NewZapLogger(config.GetConfig().Log)
	if err != nil {
		log.Fatalf("Create logger failed. Error:%v\n", err)
	}
	defer logger.Instance.Sync()

	e := echo.New()
	e.HideBanner = true

	httpServer := controllers.NewServer(Version, e, logger.Instance)

	logger.Info("Version = %s", Version)
	logger.Info(config.GetConfig().Service.OpenMsg)

	httpServer.LoadRoutes()

	err = httpServer.Start()
	if err != nil {
		logger.Error("server start failed", zap.Error(err))
	}

}
