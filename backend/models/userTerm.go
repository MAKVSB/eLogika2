package models

import (
	"time"

	"gorm.io/gorm"
)

type UserTerm struct {
	CommonModel
	ID          uint           `gorm:"primarykey"`
	CreatedAt   time.Time      `gorm:"notnull"`
	CreatedByID uint           `gorm:"notnull"`
	CreatedBy   *User          ``
	DeletedAt   gorm.DeletedAt ``
	DeletedByID *uint          ``
	DeletedBy   *User          ``

	UserID uint `gorm:"notnull"`
	TermID uint `gorm:"notnull"`

	User *User ``
	Term *Term ``

	//Additional data
	Results []*CourseItemResult `gorm:"-"`
}

func (UserTerm) TableName() string {
	return "user_terms"
}
