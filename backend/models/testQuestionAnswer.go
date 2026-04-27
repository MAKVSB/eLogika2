package models

type TestQuestionAnswer struct {
	CommonModel
	ID uint `gorm:"primarykey"`

	TestQuestionID uint `gorm:"notnull"`
	AnswerID       uint `gorm:"notnull"`
	Order          uint `gorm:"notnull"`

	Answer *Answer ``
}
