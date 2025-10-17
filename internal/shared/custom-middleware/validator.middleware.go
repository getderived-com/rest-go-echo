package customMiddleware

import (
	httpResponse "backend/internal/shared/http-response"

	"github.com/go-playground/validator/v10"
)

type (
	CustomValidator struct {
		Validator *validator.Validate
	}
)

func (cv *CustomValidator) Validate(i interface{}) error {
	if err := cv.Validator.Struct(i); err != nil {
		return httpResponse.BadRequestError(err.Error())
	}
	return nil
}
