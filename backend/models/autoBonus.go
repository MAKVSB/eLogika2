package models

import "time"

type AutoBonusAssignment struct {
	ID           uint      `gorm:"primarykey"`
	CourseID     uint      ``
	Points       float64   ``
	StudentID    uint      ``
	AssignedAt   time.Time ``
	AssignedByID uint      ``

	Student    *User   ``
	Course     *Course ``
	AssignedBy *User   ``
}
