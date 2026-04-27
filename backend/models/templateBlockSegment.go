package models

import (
	"time"

	"elogika.vsb.cz/backend/modules/common/enums"
	"gorm.io/gorm"
)

type TemplateBlockSegment struct {
	CommonModel
	ID        uint           `gorm:"primarykey"`
	CreatedAt time.Time      `gorm:"notnull"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime;notnull"`
	DeletedAt gorm.DeletedAt ``

	TemplateBlockID uint                     `gorm:"notnull"`
	ChapterID       *uint                    ``
	CategoryID      *uint                    ``
	QuestionCount   uint                     `gorm:"notnull"`
	StepsMode       *enums.StepSelectionEnum ``
	FilterBy        enums.CategoryFilterEnum `gorm:"notnull;size:5"`

	Chapter   *Chapter        ``
	Category  *Category       ``
	Steps     []Step          `gorm:"many2many:template_segment_steps;"`
	Questions []QuestionGroup `gorm:"many2many:template_segment_questions;"`
}

func (TemplateBlockSegment) TableName() string {
	return "template_block_segments"
}
