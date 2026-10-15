package services_course_item

import (
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/repositories"
	"gorm.io/gorm"
)

func (r *courseItemService) RoleBasedFilter(
	dbRef *gorm.DB,
	courseId uint,
	userRole enums.CourseUserRoleEnum,
	userId uint,
) (*func(*gorm.DB) *gorm.DB, *common.ErrorResponse) {
	switch userRole {
	case enums.CourseUserRoleAdmin:
		return nil, nil
	case enums.CourseUserRoleGarant:
		roleModifier := func(db *gorm.DB) *gorm.DB {
			return db.Where("created_by_role = ?", enums.CourseUserRoleGarant)
		}
		return &roleModifier, nil
	case enums.CourseUserRoleTutor:
		roleModifier := func(db *gorm.DB) *gorm.DB {
			return db.Where(
				"created_by_role = ? OR (created_by_role = ? AND created_by_id = ?)",
				enums.CourseUserRoleGarant,
				enums.CourseUserRoleTutor,
				userId,
			)
		}
		return &roleModifier, nil
	case enums.CourseUserRoleStudent:
		courseRepo := repositories.NewCourseRepository()

		tutorIds, err := courseRepo.GetStudentTutorIds(dbRef, courseId, userId)
		if err != nil {
			return nil, err
		}
		roleModifier := func(db *gorm.DB) *gorm.DB {
			return db.Where(
				"created_by_role = ? OR (created_by_role = ? and created_by_id in ?)",
				enums.CourseUserRoleGarant,
				enums.CourseUserRoleTutor,
				tutorIds,
			)
		}
		return &roleModifier, nil
	default:
		return nil, &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
			Details: "Code: 111",
		}
	}
}
