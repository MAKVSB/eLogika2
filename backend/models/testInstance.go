package models

import (
	"time"

	"elogika.vsb.cz/backend/modules/common/enums"
	"gorm.io/gorm"
)

type TestInstance struct {
	CommonModel
	ID        uint           `gorm:"primarykey"`
	CreatedAt time.Time      `gorm:"notnull"`
	DeletedAt gorm.DeletedAt ``

	State     enums.TestInstanceStateEnum `gorm:"notnull;size:10"`
	Form      enums.TestInstanceFormEnum  `gorm:"notnull;size:8"`
	StartedAt *time.Time                  `` // Time that the test started at
	EndsAt    *time.Time                  `` // Time until the student must end the instance
	EndedAt   *time.Time                  `` // Time that the intance actually ended (Student finishes test or automatic job marks as finished)

	TestID        uint `gorm:"notnull"`
	ParticipantID uint `gorm:"notnull"`
	TermID        uint `gorm:"notnull"`
	CourseItemID  uint `gorm:"notnull"`

	Test        *Test       ``
	Participant *User       ``
	Term        *Term       ``
	CourseItem  *CourseItem ``

	Questions        []*TestInstanceQuestion ``
	Result           *CourseItemResult       ``
	RecognizerFiles  []*RecognizerFile       ``
	SessionTokens    []string                `gorm:"serializer:json"`
	LastSessionToken string                  ``
}

func (ti TestInstance) IsExpired(timeNow time.Time) bool {
	if ti.State == enums.TestInstanceStateActive {
		return ti.EndsAt.Add(time.Minute * 1).Before(timeNow)
	} else {
		return true
	}
}
