package services_test

import (
	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"gorm.io/gorm"
)

func (ts *testService) ListTests(
	dbRef *gorm.DB,
	courseID uint,
	courseItemID uint,
	termID *uint,
	userID uint,
	userRole enums.CourseUserRoleEnum,
	filters *(func(*gorm.DB) *gorm.DB),
	full bool,
	searchParams *common.SearchRequest,
) ([]*models.Test, int64, *common.ErrorResponse) {
	switch userRole {
	case enums.CourseUserRoleAdmin:
		return ts.testRepo.ListTests(dbRef, courseID, courseItemID, termID, userID, filters, full, searchParams)
	case enums.CourseUserRoleGarant:
		return ts.testRepo.ListTests(dbRef, courseID, courseItemID, termID, userID, filters, full, searchParams)
	case enums.CourseUserRoleTutor:
		return ts.testRepo.ListTests(dbRef, courseID, courseItemID, termID, userID, filters, full, searchParams)
	default:
		return nil, 0, &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
			Details: "Code: 113",
		}
	}
}

func (ts *testService) ListTestInstances(
	dbRef *gorm.DB,
	courseItemID uint,
	termID *uint,
	testID uint,
	userID uint,
	userRole enums.CourseUserRoleEnum,
	filters *(func(*gorm.DB) *gorm.DB),
	full bool,
	searchParams *common.SearchRequest,
) ([]*models.TestInstance, int64, *common.ErrorResponse) {
	switch userRole {
	case enums.CourseUserRoleAdmin:
		return ts.testRepo.ListTestInstances(dbRef, courseItemID, termID, testID, userID, filters, full, searchParams)
	case enums.CourseUserRoleGarant:
		return ts.testRepo.ListTestInstances(dbRef, courseItemID, termID, testID, userID, filters, full, searchParams)
	case enums.CourseUserRoleTutor:
		// TODO TODO TODO CHECK
		var tutoredClasses []uint
		if err := dbRef.
			Model(&models.ClassTutor{}).
			Where("user_id = ?", userID).
			Pluck("class_id", &tutoredClasses).Error; err != nil {
			return nil, 0, &common.ErrorResponse{
				Code:    404,
				Message: "Failed to fetch tutored classes",
				Details: err.Error(),
			}
		}
		modifier := func(db *gorm.DB) *gorm.DB {
			if filters != nil {
				db = (*filters)(db)
			}
			return db.Joins("INNER JOIN class_students ON class_students.user_id = test_instances.participant_id AND class_students.class_id in ?", tutoredClasses)
		}
		return ts.testRepo.ListTestInstances(dbRef, courseItemID, termID, testID, userID, &modifier, full, searchParams)
	default:
		return nil, 0, &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
			Details: "Code: 114",
		}
	}
}
