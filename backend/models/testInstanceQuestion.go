package models

type TestInstanceQuestion struct {
	CommonModel
	ID             uint `gorm:"primarykey"`
	TestInstanceID uint `gorm:"notnull"`

	TestQuestionID         uint                          `gorm:"notnull"`
	TextAnswer             *TipTapContent                `gorm:"serializer:json;type:varbinary(max)"`
	TextAnswerReviewedByID *uint                         ``
	TextAnswerPercentage   float64                       `gorm:"notnull"`
	Answers                []*TestInstanceQuestionAnswer ``
	EarnedIPoints          int                           `gorm:"notnull"`

	// TextAnswerReviewedBy *User         ``
	TestInstance *TestInstance ``
	TestQuestion *TestQuestion ``
}
