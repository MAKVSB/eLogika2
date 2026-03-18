package models

import (
	"time"

	"elogika.vsb.cz/migrator/models/enums"
	"gorm.io/gorm"
)

type CourseItem struct {
	CommonModel
	ID            uint                     `gorm:"primarykey"`
	CreatedAt     time.Time                ``
	CreatedById   uint                     ``
	CreatedByRole enums.CourseUserRoleEnum ``
	CreatedBy     *User                    ``
	UpdatedAt     time.Time                `gorm:"autoUpdateTime"`
	DeletedAt     gorm.DeletedAt           ``
	Version       uint                     ``

	Name              string                      ``
	Type              enums.CourseItemTypeEnum    ``
	PointsMin         uint                        ``
	PointsMax         uint                        ``
	Mandatory         bool                        ``
	StudyForm         enums.StudyFormEnum         ``
	MaxAttempts       uint                        ``
	AllowNegative     bool                        ``
	ManagedBy         enums.CourseUserRoleEnum    ``
	EvaluateByAttempt enums.EvaluateByAttemptEnum ``
	IncludeInResults  bool                        ``

	ActivityDetailID *uint ``
	TestDetailID     *uint ``
	GroupDetailID    *uint ``
	ParentID         *uint ``
	CourseID         uint  ``

	ActivityDetail *CourseItemActivity ``
	TestDetail     *CourseItemTest     ``
	GroupDetail    *CourseItemGroup    ``
	Children       []*CourseItem       `gorm:"foreignKey:ParentID"`
	Parent         *CourseItem         ``
}

func (CourseItem) TableName() string {
	return "course_items"
}
