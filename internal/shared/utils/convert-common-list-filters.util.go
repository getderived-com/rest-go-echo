package utils

import (
	commonModels "backend/internal/shared/models"
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/labstack/echo/v4"
)

func ConvertCommonListFilters(c echo.Context) *commonModels.ListFilters {
	filters := new(commonModels.ListFilters)

	if err := c.Bind(filters); err != nil {
		return nil
	}
	page, _ := strconv.Atoi(c.QueryParam("page"))
	limit, _ := strconv.Atoi(c.QueryParam("limit"))

	filters.Page = int32(page)
	filters.Limit = int32(limit)
	sortJSON := c.QueryParam("sort")
	if sortJSON != "" {
		if err := json.Unmarshal([]byte(sortJSON), &filters.Sort); err != nil {
			fmt.Println("Error parsing sort:", err)
		}
	}

	// Parse Fields
	fieldsJSON := c.QueryParam("fields")
	if fieldsJSON != "" {
		if err := json.Unmarshal([]byte(fieldsJSON), &filters.Fields); err != nil {
			fmt.Println("Error parsing fields:", err)
		}
	}

	// Parse Filters
	filtersJSON := c.QueryParam("filters")
	if filtersJSON != "" {
		if err := json.Unmarshal([]byte(filtersJSON), &filters.Filters); err != nil {
			fmt.Println("Error parsing filters:", err)
		}
	}

	return filters
}
