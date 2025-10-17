package pkg

import (
	"backend/internal/pkg/_health"

	// ADD IMPORT HERE

	"github.com/labstack/echo/v4"
)

func PublicRoutesInit(api *echo.Group) {
	_health.HealthRoutes(api.Group("/health"))

	// ADD ROUTES HERE
}
