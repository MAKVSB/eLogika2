package services_course_item

import (
	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"gorm.io/gorm"
)

func (r *courseItemService) ListCourseItems(
	dbRef *gorm.DB,
	courseId uint,
	userId uint,
	userRole enums.CourseUserRoleEnum,
	filters *(func(*gorm.DB) *gorm.DB),
	full bool,
	searchParams *common.SearchRequest,
	recursive bool,
	parentSearch string,
	studyForm string,
) ([]*models.CourseItem, int64, *common.ErrorResponse) {
	roleBasedModfifier, err := r.RoleBasedFilter(dbRef, courseId, userRole, userId)
	if err != nil {
		return nil, 0, err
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

	items, itemcount, err := r.courseItemRepo.ListCourseItems(dbRef, courseId, userId, &combinedModifier, full, searchParams, recursive, parentSearch, studyForm)

	for _, item := range items {
		item.AssignCoursePermissions(userId, userRole)
	}

	if userRole == enums.CourseUserRoleStudent {
		return items, itemcount, &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
			Details: "Code: 110",
		}
	}

	return items, itemcount, err
}
