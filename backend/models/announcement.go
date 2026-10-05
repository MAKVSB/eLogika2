package models

import (
	"time"

	"elogika.vsb.cz/backend/modules/common/enums"
	"gorm.io/gorm"
)

type Announcement struct {
	CommonModel
	ID            uint                     `gorm:"primarykey"`
	CreatedAt     time.Time                `gorm:"notnull"`
	CreatedByID   uint                     `gorm:"notnull"`
	CreatedBy     *User                    ``
	CreatedByRole enums.CourseUserRoleEnum `gorm:"notnull"`
	UpdatedAt     time.Time                `gorm:"autoUpdateTime;notnull"`
	UpdatedByID   uint                     `gorm:"notnull"`
	UpdatedBy     *User                    ``
	DeletedAt     gorm.DeletedAt           ``
	Version       uint                     `gorm:"notnull"`

	Title        string         `gorm:"notnull;size:100"`
	Content      *TipTapContent `gorm:"serializer:json;type:varbinary(max)"`
	ContentFiles []*File        `gorm:"many2many:announcement_content_files;"`
	CourseID     *uint          `gorm:"notnull"`
	Color        string         `gorm:"notnull;size:20"`
	Active       bool           ``

	TimeFrom *time.Time `gorm:"index"`
	TimeTo   *time.Time `gorm:"index"`

	Course *Course ``
}
