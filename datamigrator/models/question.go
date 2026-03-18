package models

import (
	"time"

	"elogika.vsb.cz/migrator/models/enums"
	"gorm.io/gorm"
)

type Question struct {
	CommonModel
	ID          uint           `gorm:"primarykey"`
	CreatedAt   time.Time      ``
	CreatedByID uint           ``
	UpdatedAt   time.Time      `gorm:"autoUpdateTime"`
	UpdatedByID uint           ``
	DeletedAt   gorm.DeletedAt ``
	Version     uint           ``

	QuestionGroupID    uint                     ``                                           // Question origin tracking
	Title              string                   ``                                           // Title of the question
	Content            *TipTapContent           `gorm:"serializer:json;type:varbinary(max)"` // The text of the answer
	ContentFiles       []*File                  `gorm:"many2many:question_content_files;"`   // Files related to content
	TimeToRead         int                      ``                                           // Time to read the question
	TimeToProcess      int                      ``                                           // Time to common solution (building a graph or similar)
	QuestionType       enums.QuestionTypeEnum   ``                                           // Type of the question
	QuestionFormat     enums.QuestionFormatEnum ``                                           // Format of the question
	IncludeAnswerSpace bool                     ``                                           // Defines if a box of empty space should be included after open question
	ManagedBy          enums.CourseUserRoleEnum ``                                           // Role of user who manages it
	Active             bool                     ``                                           // If the question can be picked during test generation
	AnswerCount        uint                     ``

	QuestionGroup *QuestionGroup   ``
	Answers       []QuestionAnswer ``
	CreatedBy     *User            ``
	UpdatedBy     *User            ``
	CourseLink    *CourseQuestion  ``
}

func (Question) TableName() string {
	return "questions"
}
