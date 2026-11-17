package dtos

import (
	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/services/inbus"
)

type StudentAttendanceDTO struct {
	AttendedExercises uint `json:"attendedExercises"`
	TotalExercises    uint `json:"totalExercises"`
	AttendedLectures  uint `json:"attendedLectures"`
	TotalLectures     uint `json:"totalLectures"`

	RequiredLectures  models.AttendanceRequirement `json:"requiredLectures"`
	RequiredExercises models.AttendanceRequirement `json:"requiredExercises"`
}

func (m StudentAttendanceDTO) From(
	d *inbus.StudentAttendance,
	required models.StudyFormAttendanceRequirements,
) StudentAttendanceDTO {
	return StudentAttendanceDTO{
		AttendedExercises: d.AttendedExercises,
		TotalExercises:    d.TotalExercises,
		AttendedLectures:  d.AttendedLectures,
		TotalLectures:     d.TotalLectures,

		RequiredLectures:  required.Lectures,
		RequiredExercises: required.Exercises,
	}
}
