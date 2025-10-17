package commonModels

type ListFilters struct {
	Limit   int32
	Page    int32
	Sort    map[string]string      `json:"sort"`    // eg: {"field": "asc/desc"}
	Fields  []string               `json:"fields"`  // eg: ["name", "age"]
	Filters map[string]interface{} `json:"filters"` //eg: {"field": "eq|1|t"}
}
