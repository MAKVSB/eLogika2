package dtos

import (
	"elogika.vsb.cz/backend/models"
)

type AnnouncementDTO struct {
	ID      uint `json:"id"`
	Version uint `json:"version"`

	Title   string                `json:"title"`
	Content *models.TipTapContent `json:"content" ts_type:"JSONContent"`
	Color   string                `json:"color"`
	Active  bool                  `json:"active"`
}

func (m AnnouncementDTO) From(d *models.Announcement) AnnouncementDTO {
	questionDTO := AnnouncementDTO{
		ID:      d.ID,
		Version: d.Version,

		Title:   d.Title,
		Content: d.Content,
		Color:   d.Color,
		Active:  d.Active,
	}

	return questionDTO
}
