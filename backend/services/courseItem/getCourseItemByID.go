package services_course_item

import (
	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"gorm.io/gorm"
)

func (r *CourseItemService) GetCourseItemByID(
	dbRef *gorm.DB,
	courseID uint,
	courseItemID uint,
	userID uint,
	userRole enums.CourseUserRoleEnum,
	filters *(func(*gorm.DB) *gorm.DB),
	full bool,
	version *uint,
) (*models.CourseItem, *common.ErrorResponse) {
	var item *models.CourseItem
	var err *common.ErrorResponse

	switch userRole {
	case enums.CourseUserRoleAdmin, enums.CourseUserRoleGarant:
		item, err = r.courseItemRepo.GetCourseItemByID(dbRef, courseID, courseItemID, userID, filters, full, version)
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
		item, err = r.courseItemRepo.GetCourseItemByID(dbRef, courseID, courseItemID, userID, &modifier, full, version)
	default:
		return nil, &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
		}
	}
	if err != nil {
		return nil, err
	}

	item.AssignCoursePermissions(userID, userRole)
	if !item.IsViewable {
		return nil, &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
		}
	}
	return item, err
}
