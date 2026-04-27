package models

import "elogika.vsb.cz/backend/modules/common/enums"

type TestQuestion struct {
	CommonModel
	ID      uint `gorm:"primarykey"`
	TestID  uint `gorm:"notnull"`
	BlockID uint `gorm:"notnull"`

	QuestionID uint `gorm:"notnull"`
	Order      uint `gorm:"notnull"`

	Question        *Question                ``
	Answers         []*TestQuestionAnswer    ``
	QuestionFormat  enums.QuestionFormatEnum ``
	QuestionIPoints int                      `gorm:"notnull"`

	// Temporary helper data
	OpenAnswers   []*Answer `gorm:"-"`
	QuestionCount int       `gorm:"-"`
}
