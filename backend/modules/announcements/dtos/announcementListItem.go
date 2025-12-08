package dtos

import (
	"time"

	"elogika.vsb.cz/backend/models"
)

type AnnouncementListItemDTO struct {
	ID      uint `json:"id"`
	Version uint `json:"version"`

	Title string `json:"title"`
	Color string `json:"color"`

	CreatedAt time.Time                `json:"createdAt"`
	CreatedBy AnnouncementCreatedByDTO `json:"createdBy"`
	UpdatedAt time.Time                `json:"updatedAt"`
	UpdatedBy AnnouncementCreatedByDTO `json:"updatedBy"`
}

func (m AnnouncementListItemDTO) From(d *models.Announcement) AnnouncementListItemDTO {
	dto := AnnouncementListItemDTO{
		ID:      d.ID,
		Version: d.Version,

		Title:     d.Title,
		Color:     d.Color,
		CreatedAt: d.CreatedAt,
		CreatedBy: AnnouncementCreatedByDTO{}.From(d.CreatedBy),
		UpdatedAt: d.UpdatedAt,
		UpdatedBy: AnnouncementCreatedByDTO{}.From(d.UpdatedBy),
	}
	return dto
}
