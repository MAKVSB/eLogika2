package models

import (
	"time"

	"gorm.io/gorm"
)

type CourseItemResult struct {
	CommonModel
	ID        uint           `gorm:"primarykey"`
	CreatedAt time.Time      `gorm:"notnull"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime;notnull"`
	DeletedAt gorm.DeletedAt ``
	Version   uint           `gorm:"notnull"`

	StudentID    uint  `gorm:"notnull"`
	CourseItemID uint  `gorm:"notnull"`
	TermID       uint  `gorm:"notnull"`
	UpdatedByID  *uint ``

	TestInstanceID     *uint `` // If is a result of test. Will contain test reference
	ActivityInstanceID *uint `` // If is a result of activity. Will contain test reference

	PointsTotal       float64   `gorm:"notnull"`
	Points            float64   `gorm:"notnull"`
	BonusPoints       float64   `gorm:"notnull"`
	BonusPointsReason string    `gorm:"notnull"`
	AutoBonusPoints   float64   `gorm:"notnull"`
	Final             bool      `gorm:"notnull"` // Result is not waiting for manual intervention
	Selected          bool      `gorm:"notnull"` // Result is selected as active
	TargetTime        time.Time `gorm:"notnull"`

	CourseItem *CourseItem ``
	Term       *Term       ``
	UpdatedBy  *User       ``
	Student    *User       ``

	TestInstance     *TestInstance     `` // If is a result of test. Will contain test reference
	ActivityInstance *ActivityInstance `` // If is a result of activity. Will contain test reference
}

func (CourseItemResult) TableName() string {
	return "course_item_results"
}
