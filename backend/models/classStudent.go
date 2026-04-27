package models

import (
	"time"

	"gorm.io/gorm"
)

type ClassStudent struct {
	CommonModel
	ID        uint           `gorm:"primarykey"`
	CreatedAt time.Time      `gorm:"notnull"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime;notnull"`
	DeletedAt gorm.DeletedAt ``

	UserID  uint `gorm:"notnull"`
	ClassID uint `gorm:"notnull"`

	User  *User  ``
	Class *Class ``
}
