package unitprice

type UnitPriceListRes struct {
	Data     []UnitPriceDTO `json:"data"`
	Page     int            `json:"page"`
	PageSize int            `json:"page_size"`
	Total    int64          `json:"total"`
}

func toListRes(items []UnitPriceDTO, page, pageSize int, total int64) UnitPriceListRes {
	return UnitPriceListRes{
		Data:     items,
		Page:     page,
		PageSize: pageSize,
		Total:    total,
	}
}
