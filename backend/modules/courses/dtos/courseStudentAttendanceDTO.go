package dtos

import (
	courseItemDtos "elogika.vsb.cz/backend/modules/course_items/dtos"
)

type CourseStudentAttendanceDTO struct {
	UserID     uint                                `json:"userId"`
	Attendance courseItemDtos.StudentAttendanceDTO `json:"attendance"`
}
