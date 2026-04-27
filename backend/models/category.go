package models

import (
	"time"

	"gorm.io/gorm"
)

type Category struct {
	CommonModel
	ID        uint           `gorm:"primarykey"`
	CreatedAt time.Time      `gorm:"notnull"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime;notnull"`
	DeletedAt gorm.DeletedAt ``
	Version   uint           `gorm:"notnull"`

	CourseID      uint   `gorm:"notnull"`
	ChapterID     uint   `gorm:"notnull"`
	Name          string `gorm:"notnull;size:100"`
	MaxDifficulty uint   ``

	Steps   []*Step  ``
	Chapter *Chapter ``
}

func (Category) TableName() string {
	return "categories"
}
