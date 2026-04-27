package models

import (
	"elogika.vsb.cz/backend/modules/common/enums"
)

type CourseItemTest struct {
	CommonModel
	ID uint `gorm:"primarykey"`

	TestType        enums.QuestionTypeEnum `gorm:"notnull;size:10"`
	TestTemplateID  uint                   `gorm:"notnull"`
	TimeLimit       uint                   `gorm:"notnull"`
	ShowTest        bool                   `gorm:"notnull"`
	ShowCorrectness bool                   `gorm:"notnull"`
	AllowOffline    bool                   `gorm:"notnull"`
	IsPaper         bool                   `gorm:"notnull"`
	IPRanges        string                 `gorm:"notnull"`
	RRWeb           bool                   `gorm:"notnull"`

	TestTemplate *Template ``
}

func (CourseItemTest) TableName() string {
	return "course_item_tests"
}
