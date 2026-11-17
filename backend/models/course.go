package models

import (
	"time"

	"elogika.vsb.cz/backend/modules/common/enums"
	"gorm.io/gorm"
)

type CourseImportOptions struct {
	Date string `json:"date"`
	Code string `json:"code"`
	// Inbus IDs resolved from Code and Date. They are recalculated on every course save,
	// so they are never set by the client.
	SemesterID       *uint `json:"semesterId" validate:"optional"`
	SubjectVersionID *uint `json:"subjectId" validate:"optional"`
}

type Course struct {
	CommonModel
	ID        uint           `gorm:"primarykey"`
	CreatedAt time.Time      `gorm:"notnull"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime;notnull"`
	DeletedAt gorm.DeletedAt ``
	Version   uint           `gorm:"notnull"`

	Name          string              `gorm:"notnull"`
	Content       *TipTapContent      `gorm:"serializer:json;type:varbinary(max)"`
	ContentFiles  []*File             `gorm:"many2many:course_content_files;"`
	Shortname     string              `gorm:"notnull;size:10"`
	Public        bool                `gorm:"notnull"`
	Year          uint                `gorm:"notnull"`
	Semester      enums.SemesterEnum  `gorm:"notnull;size:20"`
	ChapterID     *uint               ``
	PointsMin     float64             `gorm:"notnull"`
	PointsMax     float64             `gorm:"notnull"`
	ImportOptions CourseImportOptions `gorm:"serializer:json"`

	Announcements  []*Announcement ``
	AutoBonusOrder []uint          `gorm:"serializer:json"`
}
