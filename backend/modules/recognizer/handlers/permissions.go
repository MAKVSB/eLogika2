package handlers

import (
	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"gorm.io/gorm"
)

// CheckTestPermission verifies whether the user is allowed to work with given test.
// It first determines which course the test belongs to (without requiring any
// permissions) and then allows the request if the user is a system admin, or has
// at least tutor role (TUTOR/GARANT/ADMIN) in that course.
func CheckTestPermission(dbRef *gorm.DB, userId uint, testId uint) *common.ErrorResponse {
	// Determine the course of the test (unauthenticated lookup)
	var test models.Test
	if err := dbRef.
		Select("id", "course_id").
		First(&test, testId).Error; err != nil {
		return &common.ErrorResponse{
			Code:    404,
			Message: "Test not found",
			Details: err.Error(),
		}
	}

	// System admins are allowed everywhere
	var user models.User
	if err := dbRef.
		Select("id", "type").
		First(&user, userId).Error; err != nil {
		return &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions for this test",
			Details: err.Error(),
		}
	}
	if user.Type == enums.UserTypeAdmin {
		return nil
	}

	// Otherwise the user needs at least tutor role in the course of the test
	var courseUser models.CourseUser
	if err := dbRef.
		Where("course_id = ?", test.CourseID).
		Where("user_id = ?", userId).
		First(&courseUser).Error; err != nil {
		return &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions for this test",
			Details: err.Error(),
		}
	}

	if !courseUser.HasRole(enums.CourseUserRoleTutor) &&
		!courseUser.HasRole(enums.CourseUserRoleGarant) &&
		!courseUser.HasRole(enums.CourseUserRoleAdmin) {
		return &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions for this test",
		}
	}

	return nil
}
