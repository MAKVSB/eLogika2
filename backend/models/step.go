package models

import (
	"time"

	"gorm.io/gorm"
)

type Step struct {
	CommonModel
	ID        uint           `gorm:"primarykey"`
	CreatedAt time.Time      `gorm:"notnull"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime;notnull"`
	DeletedAt gorm.DeletedAt ``

	CategoryID uint   `gorm:"notnull"`
	Name       string `gorm:"notnull;size:100"`
	Difficulty uint   `gorm:"notnull"`
}

func (Step) TableName() string {
	return "steps"
}
