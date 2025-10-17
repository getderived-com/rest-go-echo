package _health

import (
	"github.com/labstack/echo/v4"
)

func HealthRoutes(api *echo.Group) {
	api.GET("/check", HealthHandler)
}
