package models

import (
	"time"

	"gorm.io/gorm"
)

type CourseQuestion struct {
	CommonModel
	ID        uint           `gorm:"primarykey"`
	CreatedAt time.Time      `gorm:"notnull"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime;notnull"`
	DeletedAt gorm.DeletedAt ``
	Version   uint           `gorm:"notnull"`

	CourseID   uint    `gorm:"notnull"`
	QuestionID uint    `gorm:"notnull"`
	ChapterID  uint    `gorm:"notnull"` // ID of the chapter
	CategoryID *uint   ``               // ID of the category
	Difficulty float64 `gorm:"notnull"`

	Course   *Course   ``
	Question *Question ``
	Chapter  *Chapter  ``
	Category *Category ``
	Steps    []*Step   `gorm:"many2many:question_steps;"`
}

func (CourseQuestion) TableName() string {
	return "course_questions"
}
