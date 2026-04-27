package services_course_item

import "elogika.vsb.cz/backend/repositories"

type courseItemService struct {
	courseItemRepo repositories.CourseItemRepositoryI
}

func NewCourseItemService(courseItemRepo repositories.CourseItemRepositoryI) *courseItemService {
	return &courseItemService{courseItemRepo}
}
