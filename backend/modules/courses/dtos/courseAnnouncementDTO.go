package dtos

import (
	"time"

	"elogika.vsb.cz/backend/models"
)

type CourseAnnouncementDTO struct {
	ID        uint                      `json:"id"`
	UpdatedAt time.Time                 `json:"updatedAt"`
	UpdatedBy CourseAnnouncementUserDTO `json:"updatedBy"`

	Title   string                `json:"title"`
	Content *models.TipTapContent `json:"content"`
	Color   string                `json:"color"`
}

func (m CourseAnnouncementDTO) From(d *models.Announcement) CourseAnnouncementDTO {
	dto := CourseAnnouncementDTO{
		ID:        d.ID,
		UpdatedAt: d.UpdatedAt,
		UpdatedBy: CourseAnnouncementUserDTO{}.From(d.UpdatedBy),

		Title:   d.Title,
		Content: d.Content,
		Color:   d.Color,
	}

	return dto
}
