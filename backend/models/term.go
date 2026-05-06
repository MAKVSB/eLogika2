package models

import (
	"time"

	"gorm.io/gorm"
)

type Term struct {
	CommonModel
	ID          uint           `gorm:"primarykey"`
	CreatedAt   time.Time      `gorm:"notnull"`
	CreatedByID uint           `gorm:"notnull"`
	UpdatedAt   time.Time      `gorm:"autoUpdateTime;notnull"`
	DeletedAt   gorm.DeletedAt ``
	Version     uint           `gorm:"notnull"`

	CourseID     uint      `gorm:"notnull"`
	CourseItemID uint      `gorm:"notnull"`
	Name         string    `gorm:"notnull;size:100"`
	ActiveFrom   time.Time `gorm:"notnull"`
	ActiveTo     time.Time `gorm:"notnull"`
	RequiresSign bool      `gorm:"notnull"`
	SignInFrom   time.Time `gorm:"notnull"`
	SignInTo     time.Time `gorm:"notnull"`
	SignOutFrom  time.Time `gorm:"notnull"`
	SignOutTo    time.Time `gorm:"notnull"`
	OfflineTo    time.Time `gorm:"notnull"`
	Classroom    string    `gorm:"notnull;size:50"`
	StudentsMax  uint      `gorm:"notnull"`
	PerClass     bool      `gorm:"notnull"`
	Tries        uint      `gorm:"notnull"`

	Students   []UserTerm  ``
	Course     *Course     ``
	CourseItem *CourseItem ``

	// Result calculation
	Results []*CourseItemResult ``
	Joined  *UserTerm           ``
	Source  string              `gorm:"-"`
}

func (Term) TableName() string {
	return "terms"
}
