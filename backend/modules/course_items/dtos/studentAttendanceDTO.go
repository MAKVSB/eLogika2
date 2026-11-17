package dtos

import (
	"elogika.vsb.cz/backend/services/inbus"
)

type StudentAttendanceDTO struct {
	AttendedExercises uint `json:"attendedExercises"`
	TotalExercises    uint `json:"totalExercises"`
	AttendedLectures  uint `json:"attendedLectures"`
	TotalLectures     uint `json:"totalLectures"`
}

func (m StudentAttendanceDTO) From(d *inbus.StudentAttendance) StudentAttendanceDTO {
	return StudentAttendanceDTO{
		AttendedExercises: d.AttendedExercises,
		TotalExercises:    d.TotalExercises,
		AttendedLectures:  d.AttendedLectures,
		TotalLectures:     d.TotalLectures,
	}
}
