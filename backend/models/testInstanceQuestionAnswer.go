package models

type TestInstanceQuestionAnswer struct {
	CommonModel
	ID                     uint `gorm:"primarykey"`
	TestInstanceQuestionID uint `gorm:"notnull"`
	TestQuestionAnswerID   uint `gorm:"notnull"`

	Selected bool `gorm:"notnull"`

	TestQuestionAnswer *TestQuestionAnswer ``
}
