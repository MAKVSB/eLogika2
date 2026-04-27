package models

import (
	"time"

	"gorm.io/gorm"
)

type Chapter struct {
	CommonModel
	ID        uint           `gorm:"primarykey"`
	CreatedAt time.Time      `gorm:"notnull"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime;notnull"`
	DeletedAt gorm.DeletedAt ``
	Version   uint           `gorm:"notnull"`

	CourseID uint           `gorm:"notnull"`
	Name     string         `gorm:"notnull;size:100"`
	ParentID *uint          ``
	Content  *TipTapContent `gorm:"serializer:json;type:varbinary(max)"`
	Visible  bool           `gorm:"notnull"`
	Order    uint           `gorm:"notnull"`

	ContentFiles []*File     `gorm:"many2many:chapter_files;"`
	Parent       *Chapter    ``
	Childs       []*Chapter  `gorm:"foreignKey:ParentID"`
	Categories   []*Category ``
}

func (Chapter) TableName() string {
	return "chapters"
}
