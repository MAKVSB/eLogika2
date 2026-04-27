package models

import (
	"time"

	"gorm.io/gorm"
)

type Test struct {
	CommonModel
	ID        uint           `gorm:"primarykey"`
	CreatedAt time.Time      `gorm:"notnull"`
	DeletedAt gorm.DeletedAt ``

	CourseID     uint `gorm:"notnull"`
	CourseItemID uint `gorm:"notnull"`
	TermID       uint `gorm:"notnull"`
	CreatedByID  uint `gorm:"notnull"`

	Name  string `gorm:"notnull;size:100"`
	Group string `gorm:"notnull;size:30"`

	Course     *Course         ``
	CourseItem *CourseItem     ``
	Term       *Term           ``
	CreatedBy  *User           ``
	Blocks     []TestBlock     `gorm:"serializer:json"`
	Questions  []*TestQuestion ``
	Instances  []TestInstance  ``
}

type TestBlock struct {
	ID                    uint   `json:"id"`
	Title                 string `json:"title"`
	ShowName              bool   `json:"showName"`
	Weight                uint   `json:"weight"`
	WrongAnswerPercentage uint   `json:"wrongAnswerPercentage"`
	AllowEmptyAnswers     bool   `json:"allowEmptyAnswers"`
}
