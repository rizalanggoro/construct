package crud

// PaginationParams carries optional list pagination. A nil pointer means no
// pagination: every matching row is returned.
type PaginationParams struct {
	Page     int
	PageSize int
}

// Normalize clamps page and pageSize into valid ranges.
func (params PaginationParams) Normalize() PaginationParams {
	if params.Page < 1 {
		params.Page = 1
	}

	if params.PageSize < 1 || params.PageSize > 100 {
		params.PageSize = 25
	}

	return params
}
