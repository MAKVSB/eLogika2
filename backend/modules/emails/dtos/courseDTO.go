package dtos

import (
	"elogika.vsb.cz/backend/models"
)

type EmailCourseDTO struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}

func (m EmailCourseDTO) From(d *models.Course) EmailCourseDTO {
	dto := EmailCourseDTO{
		ID:   d.ID,
		Name: d.Name,
	}

	return dto
}

func (EmailCourseDTO) TableName() string {
	return "courses"
}
