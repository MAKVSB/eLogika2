package models

import (
	"time"

	"elogika.vsb.cz/backend/modules/common/enums"
	"gorm.io/gorm"
)

type ClassImportOptions struct {
	Code string `json:"code"`
}

type Class struct {
	CommonModel
	ID        uint           `gorm:"primarykey"`
	CreatedAt time.Time      `gorm:"notnull"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime;notnull"`
	DeletedAt gorm.DeletedAt ``
	Version   uint           `gorm:"notnull"`

	CourseID      uint                 `gorm:"notnull"`
	Name          string               `gorm:"notnull;size:30"`
	Room          string               `gorm:"notnull;size:30"`
	Type          enums.ClassTypeEnum  `gorm:"notnull;size:2"`
	StudyForm     enums.StudyFormEnum  `gorm:"notnull;size:10"`
	TimeFrom      string               `gorm:"notnull;size:10"`
	TimeTo        string               `gorm:"notnull;size:10"`
	Day           enums.WeekDayEnum    `gorm:"notnull;size:10"`
	WeekParity    enums.WeekParityEnum `gorm:"notnull;size:7"`
	StudentLimit  uint                 `gorm:"notnull"`
	CustomDates   []time.Time          `gorm:"serializer:json"`
	ImportOptions ClassImportOptions   `gorm:"serializer:json"`

	Course   *Course        ``
	Students []ClassStudent ``
	Tutors   []ClassTutor   ``
}
