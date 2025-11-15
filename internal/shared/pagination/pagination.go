package pagination

import "math"

type Params struct {
	Page     int `json:"page"`
	PageSize int `json:"page_size"`
	Offset   int `json:"offset"`
}

type Result struct {
	Page         int   `json:"page"`
	PageSize     int   `json:"page_size"`
	Total        int64 `json:"total"`
	TotalPages   int   `json:"total_pages"`
	HasNext      bool  `json:"has_next"`
	HasPrevious  bool  `json:"has_previous"`
	NextPage     *int  `json:"next_page,omitempty"`
	PreviousPage *int  `json:"previous_page,omitempty"`
}

func NewParams(page, pageSize int) Params {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100 // Max limit
	}

	offset := (page - 1) * pageSize
	return Params{
		Page:     page,
		PageSize: pageSize,
		Offset:   offset,
	}
}

func NewResult(params Params, total int64) Result {
	totalPages := int(math.Ceil(float64(total) / float64(params.PageSize)))
	hasNext := params.Page < totalPages
	hasPrevious := params.Page > 1

	result := Result{
		Page:        params.Page,
		PageSize:    params.PageSize,
		Total:       total,
		TotalPages:  totalPages,
		HasNext:     hasNext,
		HasPrevious: hasPrevious,
	}

	if hasNext {
		next := params.Page + 1
		result.NextPage = &next
	}

	if hasPrevious {
		prev := params.Page - 1
		result.PreviousPage = &prev
	}

	return result
}