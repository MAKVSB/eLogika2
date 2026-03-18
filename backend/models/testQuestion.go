package models

import "elogika.vsb.cz/backend/modules/common/enums"

type TestQuestion struct {
	CommonModel
	ID      uint `gorm:"primarykey"`
	TestID  uint
	BlockID uint

	QuestionID uint ``
	Order      uint ``

	Question        *Question                ``
	Answers         []*TestQuestionAnswer    ``
	QuestionFormat  enums.QuestionFormatEnum ``
	QuestionIPoints int                      ``

	// Temporary helper data
	OpenAnswers   []*Answer `gorm:"-"`
	QuestionCount int       `gorm:"-"`
}
