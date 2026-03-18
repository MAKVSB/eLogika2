package dtos

import (
	"elogika.vsb.cz/backend/models"
)

type EmailClassDTO struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}

func (m EmailClassDTO) From(d *models.Class) EmailClassDTO {
	return EmailClassDTO{
		ID:   d.ID,
		Name: d.Name,
	}
}

func (EmailClassDTO) TableName() string {
	return "classes"
}
