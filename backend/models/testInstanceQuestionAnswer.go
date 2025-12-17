package models

type TestInstanceQuestionAnswer struct {
	CommonModel
	ID                     uint `gorm:"primarykey"`
	TestInstanceQuestionID uint ``
	TestQuestionAnswerID   uint ``

	Selected bool ``

	TestQuestionAnswer *TestQuestionAnswer ``
}
