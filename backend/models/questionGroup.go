package models

import (
	"time"

	"gorm.io/gorm"
)

type QuestionGroup struct {
	CommonModel
	ID        uint           `gorm:"primarykey"`
	CreatedAt time.Time      `gorm:"notnull"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime;notnull"`
	DeletedAt gorm.DeletedAt ``

	OriginalName string     `gorm:"notnull;size:100"` // Original name of the question
	Questions    []Question ``
}

func (QuestionGroup) TableName() string {
	return "question_groups"
}
