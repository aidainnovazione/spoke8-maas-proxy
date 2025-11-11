package controllers

import (
	"maas-proxy/internal/config"
	"net/http"

	"maas-proxy/internal/dtos"

	"github.com/labstack/echo/v4"
)

func GetConfigController() func(c echo.Context) error {
	return func(c echo.Context) error {

		return c.JSON(http.StatusOK, dtos.NewConfigurationDto(config.GetConfig()))
	}
}
