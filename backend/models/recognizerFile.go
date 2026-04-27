package models

import (
	"time"

	"gorm.io/gorm"
)

type RecognizerFile struct {
	CommonModel
	ID        uint           `gorm:"primarykey"`
	CreatedAt time.Time      `gorm:"notnull"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime;notnull"`
	DeletedAt gorm.DeletedAt ``

	FileID         uint          `gorm:"notnull"`
	File           *File         ``
	TestInstanceID uint          `gorm:"notnull"`
	UniqueIdent    string        `gorm:"notnull"`
	TestInstance   *TestInstance ``
}
