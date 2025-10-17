package _health

import (
	httpResponse "backend/internal/shared/http-response"

	"github.com/labstack/echo/v4"
)

func HealthHandler(c echo.Context) error {
	return httpResponse.SuccessJson(c, "OK", "OK")
}
