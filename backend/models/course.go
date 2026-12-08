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

// AttendanceRequirement is the attendance a student needs to reach, expressed either as a
// percentage or as an exact count (Unit picks which one Value means). It is not currently
// enforced anywhere; it is stored so course settings have a single place to define it ahead
// of the enforcement logic.
type AttendanceRequirement struct {
	Value float64                             `json:"value"`
	Unit  enums.AttendanceRequirementUnitEnum `json:"unit"`
}

// StudyFormAttendanceRequirements groups the lecture/exercise requirements for one study form.
type StudyFormAttendanceRequirements struct {
	Lectures  AttendanceRequirement `json:"lectures"`
	Exercises AttendanceRequirement `json:"exercises"`
}

// CourseAttendanceRequirements splits the required attendance by study form, since fulltime
// and combined students commonly have different attendance expectations.
type CourseAttendanceRequirements struct {
	Fulltime StudyFormAttendanceRequirements `json:"fulltime"`
	Combined StudyFormAttendanceRequirements `json:"combined"`
}

func (r CourseAttendanceRequirements) ForStudyForm(studyForm *enums.StudyFormEnum) StudyFormAttendanceRequirements {
	if studyForm != nil && *studyForm == enums.StudyFormCombined {
		return r.Combined
	}
	return r.Fulltime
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

	AttendanceRequirements CourseAttendanceRequirements `gorm:"serializer:json"`

	Announcements  []*Announcement ``
	AutoBonusOrder []uint          `gorm:"serializer:json"`
}
