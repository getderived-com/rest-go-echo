package httpResponse

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

type SuccessResponse struct {
	Success bool   `json:"success"`
	Result  any    `json:"result"`
	Message string `json:"message"`
}

func BadRequestError(message string) *echo.HTTPError {
	return echo.NewHTTPError(http.StatusBadRequest, message)
}

func NotFoundError(message string) *echo.HTTPError {
	return echo.NewHTTPError(http.StatusNotFound, message)
}

func UnauthorizedError(message string) *echo.HTTPError {
	return echo.NewHTTPError(http.StatusUnauthorized, message)
}

func ForbiddenError(message string) *echo.HTTPError {
	return echo.NewHTTPError(http.StatusForbidden, message)
}

func ServerError(message string) *echo.HTTPError {
	return echo.NewHTTPError(http.StatusInternalServerError, message)
}

func SuccessJson(c echo.Context, data any, message string) error {
	return c.JSON(http.StatusOK, SuccessResponse{
		Success: true,
		Result:  data,
		Message: message,
	})
}
