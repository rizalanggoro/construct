package ahsp

type AhspListRes struct {
	Data     []AhspDTO `json:"data"`
	Page     int       `json:"page"`
	PageSize int       `json:"page_size"`
	Total    int64     `json:"total"`
}

func toListRes(items []AhspDTO, page, pageSize int, total int64) AhspListRes {
	return AhspListRes{
		Data:     items,
		Page:     page,
		PageSize: pageSize,
		Total:    total,
	}
}
