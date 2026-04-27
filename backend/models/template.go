package models

import (
	"time"

	"elogika.vsb.cz/backend/modules/common/enums"
	"gorm.io/gorm"
)

type Template struct {
	CommonModel
	ID        uint           `gorm:"primarykey"`
	CreatedAt time.Time      `gorm:"notnull"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime;notnull"`
	DeletedAt gorm.DeletedAt ``
	Version   uint           `gorm:"notnull"`

	CourseID      uint                     `gorm:"notnull"`
	Title         string                   `gorm:"notnull;size:100"`
	Description   string                   `gorm:"notnull;size:500"`
	MixBlocks     bool                     `gorm:"notnull"`
	MixEverything bool                     `gorm:"notnull"`
	Blocks        []*TemplateBlock         `gorm:"foreignKey:TemplateID"`
	CreatedByID   uint                     `gorm:"notnull"`
	ManagedBy     enums.CourseUserRoleEnum `gorm:"notnull;size:10"` // Role of user who manages it
	CreatedBy     *User                    ``

	Course *Course ``
}

func (Template) TableName() string {
	return "templates"
}
