package customMiddleware

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

func ErrorHandlerMiddleware(err error, c echo.Context) {
	if c.Response().Committed {
		return
	}
	c.Logger().Error(err)
	if httpError, ok := err.(*echo.HTTPError); ok {
		response := map[string]any{
			"success":   false,
			"message":   httpError.Message,
			"errorCode": httpError.Code,
			"details":   httpError.Message,
		}
		c.JSON(httpError.Code, response)
		return
	}

	response := map[string]any{
		"success":   false,
		"message":   "Internal Server Error",
		"errorCode": http.StatusInternalServerError,
		"details":   err.Error(),
	}
	c.JSON(http.StatusInternalServerError, response)
}
