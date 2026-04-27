package models

import "time"

type AutoBonusAssignment struct {
	ID           uint      `gorm:"primarykey"`
	CourseID     uint      `gorm:"notnull"`
	Points       float64   `gorm:"notnull"`
	StudentID    uint      `gorm:"notnull"`
	AssignedAt   time.Time `gorm:"notnull"`
	AssignedByID uint      `gorm:"notnull"`

	Student    *User   ``
	Course     *Course ``
	AssignedBy *User   ``
}
