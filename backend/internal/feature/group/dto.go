package group

import (
	"construct/backend/internal/domain"
	"construct/backend/utils"
)

type GroupDTO struct {
	ID   string `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

type CreateGroupInput struct {
	Code string `json:"code,omitempty" example:"C"`
	Name string `json:"name" example:"Pekerjaan Finishing"`
}

type UpdateGroupInput struct {
	Code *string `json:"code,omitempty" example:"C"`
	Name *string `json:"name,omitempty" example:"Pekerjaan Finishing"`
}

func toDTO(g *domain.Group) GroupDTO {
	return GroupDTO{
		ID:   utils.FormatID(g.ID),
		Code: g.Code,
		Name: g.Name,
	}
}
