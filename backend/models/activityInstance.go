package models

import (
	"time"

	"gorm.io/gorm"
)

type ActivityInstance struct {
	CommonModel
	ID        uint           `gorm:"primarykey"`
	CreatedAt time.Time      `gorm:"notnull"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime;notnull"`
	DeletedAt gorm.DeletedAt ``

	ParticipantID uint `gorm:"notnull"`
	TermID        uint `gorm:"notnull"`
	CourseItemID  uint `gorm:"notnull"`

	Content      *TipTapContent `gorm:"serializer:json;type:varbinary(max)"`
	ContentFiles []*File        `gorm:"many2many:activity_instance_content_files;"`

	Participant *User       ``
	Term        *Term       ``
	CourseItem  *CourseItem ``

	Result *CourseItemResult ``
}
