package dtos

import (
	"time"

	"elogika.vsb.cz/backend/models"
)

type AnnouncementListItemDTO struct {
	ID      uint `json:"id"`
	Version uint `json:"version"`

	Title  string `json:"title"`
	Color  string `json:"color"`
	Active bool   `json:"active"`

	CreatedAt time.Time                `json:"createdAt"`
	CreatedBy AnnouncementCreatedByDTO `json:"createdBy"`
	UpdatedAt time.Time                `json:"updatedAt"`
	UpdatedBy AnnouncementCreatedByDTO `json:"updatedBy"`

	TimeFrom *time.Time `json:"timeFrom"`
	TimeTo   *time.Time `json:"timeTo"`
}

func (m AnnouncementListItemDTO) From(d *models.Announcement) AnnouncementListItemDTO {
	dto := AnnouncementListItemDTO{
		ID:      d.ID,
		Version: d.Version,

		Title:     d.Title,
		Color:     d.Color,
		Active:    d.Active,
		CreatedAt: d.CreatedAt,
		CreatedBy: AnnouncementCreatedByDTO{}.From(d.CreatedBy),
		UpdatedAt: d.UpdatedAt,
		UpdatedBy: AnnouncementCreatedByDTO{}.From(d.UpdatedBy),

		TimeFrom: d.TimeFrom,
		TimeTo:   d.TimeTo,
	}
	return dto
}
