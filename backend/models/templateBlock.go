package models

import (
	"time"

	"elogika.vsb.cz/backend/modules/common/enums"
	"gorm.io/gorm"
)

type TemplateBlock struct {
	CommonModel
	ID        uint           `gorm:"primarykey"`
	CreatedAt time.Time      `gorm:"notnull"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime;notnull"`
	DeletedAt gorm.DeletedAt ``

	Title                 string                       `gorm:"notnull;size:100"`
	ShowName              bool                         `gorm:"notnull"`
	DifficultyFrom        uint                         `gorm:"notnull"`
	DifficultyTo          uint                         `gorm:"notnull"`
	Weight                uint                         `gorm:"notnull"`
	QuestionFormat        enums.QuestionFormatEnum     `gorm:"notnull;size:5"`
	QuestionCount         uint                         `gorm:"notnull"`
	AnswerCount           uint                         `gorm:"notnull"`
	AnswerDistribution    enums.AnswerDistributionEnum `gorm:"notnull;size:40"`
	WrongAnswerPercentage uint                         `gorm:"notnull"`
	AllowEmptyAnswers     bool                         `gorm:"notnull"`
	MixInsideBlock        bool                         `gorm:"notnull"`
	TemplateID            uint                         `gorm:"notnull"`

	Segments []*TemplateBlockSegment `gorm:"foreignKey:TemplateBlockID"`
}

func (TemplateBlock) TableName() string {
	return "template_blocks"
}
