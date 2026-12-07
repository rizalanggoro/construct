package project

import "construct/backend/internal/domain"

type ListRes struct {
	Data     []domain.Project `json:"data"`
	Page     int              `json:"page"`
	PageSize int              `json:"page_size"`
	Total    int64            `json:"total"`
}

type GetRes struct {
	Data domain.Project `json:"data"`
}

type CreateRes struct {
	Data domain.Project `json:"data"`
}

type UpdateRes struct {
	Data domain.Project `json:"data"`
}

type DeleteRes struct {
	Message string `json:"message"`
}

func toListRes(projects []domain.Project, page, pageSize int, total int64) ListRes {
	return ListRes{
		Data:     projects,
		Page:     page,
		PageSize: pageSize,
		Total:    total,
	}
}

func toGetRes(p *domain.Project) GetRes {
	return GetRes{Data: *p}
}

func toCreateRes(p *domain.Project) CreateRes {
	return CreateRes{Data: *p}
}

func toUpdateRes(p *domain.Project) UpdateRes {
	return UpdateRes{Data: *p}
}

func toDeleteRes() DeleteRes {
	return DeleteRes{Message: "Proyek berhasil dihapus."}
}
