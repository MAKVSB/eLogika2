package models

type TestQuestionAnswer struct {
	CommonModel
	ID uint `gorm:"primarykey"`

	TestQuestionID uint ``
	AnswerID       uint ``
	Order          uint ``

	Answer *Answer ``
}
