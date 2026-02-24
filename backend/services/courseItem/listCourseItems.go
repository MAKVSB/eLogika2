package services_course_item

import (
	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"gorm.io/gorm"
)

func (r *CourseItemService) ListCourseItems(
	dbRef *gorm.DB,
	courseID uint,
	userID uint,
	userRole enums.CourseUserRoleEnum,
	filters *(func(*gorm.DB) *gorm.DB),
	full bool,
	searchParams *common.SearchRequest,
	recursive bool,
	parentSearch string,
	studyForm string,
) ([]*models.CourseItem, int64, *common.ErrorResponse) {
	var items []*models.CourseItem
	var itemcount int64
	var err *common.ErrorResponse

	switch userRole {
	case enums.CourseUserRoleAdmin:
		items, itemcount, err = r.courseItemRepo.ListCourseItems(dbRef, courseID, userID, filters, full, searchParams, recursive, parentSearch, studyForm)
	case enums.CourseUserRoleGarant:
		modifier := func(db *gorm.DB) *gorm.DB {
			if filters != nil {
				db = (*filters)(db)
			}
			return db.Where("created_by_role = ?", enums.CourseUserRoleGarant)
		}
		items, itemcount, err = r.courseItemRepo.ListCourseItems(dbRef, courseID, userID, &modifier, full, searchParams, recursive, parentSearch, studyForm)
	case enums.CourseUserRoleTutor:
		modifier := func(db *gorm.DB) *gorm.DB {
			if filters != nil {
				db = (*filters)(db)
			}
			return db.Where(
				"created_by_role = ? OR (created_by_role = ? AND created_by_id = ?)",
				enums.CourseUserRoleGarant,
				enums.CourseUserRoleTutor,
				userID,
			)
		}
		items, itemcount, err = r.courseItemRepo.ListCourseItems(dbRef, courseID, userID, &modifier, full, searchParams, recursive, parentSearch, studyForm)
	default:
		return nil, 0, &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
		}
	}

	for _, item := range items {
		item.AssignCoursePermissions(userID, userRole)
	}
	return items, itemcount, err
}
