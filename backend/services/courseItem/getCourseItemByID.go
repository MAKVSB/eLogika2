package services_course_item

import (
	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"gorm.io/gorm"
)

func (r *CourseItemService) GetCourseItemByID(
	dbRef *gorm.DB,
	courseId uint,
	courseItemId uint,
	userId uint,
	userRole enums.CourseUserRoleEnum,
	filters *(func(*gorm.DB) *gorm.DB),
	full bool,
	version *uint,
) (*models.CourseItem, *common.ErrorResponse) {
	roleBasedModfifier, err := r.RoleBasedFilter(dbRef, courseId, userRole, userId)
	if err != nil {
		return nil, err
	}

	combinedModifier := func(db *gorm.DB) *gorm.DB {
		if filters != nil {
			db = (*filters)(db)
		}
		if roleBasedModfifier != nil {
			db = (*roleBasedModfifier)(db)
		}
		return db
	}

	item, err := r.courseItemRepo.GetCourseItemByID(dbRef, courseId, courseItemId, userId, &combinedModifier, full, version)
	if err != nil {
		return nil, err
	}

	item.AssignCoursePermissions(userId, userRole)

	return item, err
}
