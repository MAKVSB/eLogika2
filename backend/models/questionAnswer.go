package models

import (
	"time"

	"gorm.io/gorm"
)

type QuestionAnswer struct {
	CommonModel
	ID        uint           `gorm:"primarykey"`
	CreatedAt time.Time      `gorm:"notnull"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime;notnull"`
	DeletedAt gorm.DeletedAt ``
	Version   uint           `gorm:"notnull"`

	QuestionID uint `gorm:"notnull"`
	AnswerID   uint `gorm:"notnull"`

	Question *Question ``
	Answer   *Answer   ``
}

func (QuestionAnswer) TableName() string {
	return "question_answers"
}
