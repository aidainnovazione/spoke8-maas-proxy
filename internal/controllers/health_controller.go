package controllers

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

type Health struct {
	Status  string `json:"status"`
	Version string `json:"version"`
}

func HealthCheckController(version string) func(c echo.Context) error {
	return func(c echo.Context) error {
		health := Health{
			Status:  "OK",
			Version: version,
		}

		return c.JSON(http.StatusOK, health)
	}
}
