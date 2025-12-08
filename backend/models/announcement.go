package models

import (
	"time"

	"elogika.vsb.cz/backend/modules/common/enums"
	"gorm.io/gorm"
)

type Announcement struct {
	CommonModel
	ID            uint                     `gorm:"primarykey"`
	CreatedAt     time.Time                ``
	CreatedByID   uint                     ``
	CreatedBy     *User                    ``
	CreatedByRole enums.CourseUserRoleEnum ``
	UpdatedAt     time.Time                `gorm:"autoUpdateTime"`
	UpdatedByID   uint                     ``
	UpdatedBy     *User                    ``
	DeletedAt     gorm.DeletedAt           ``
	Version       uint                     ``

	Title        string         ``
	Content      *TipTapContent `gorm:"serializer:json;type:varbinary(max)"`
	ContentFiles []*File        `gorm:"many2many:announcement_content_files;"`
	CourseID     *uint          ``
	Color        string         ``
	Active       bool           ``

	Course *Course ``
}
