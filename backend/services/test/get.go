package services_test

import (
	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/repositories"
	"elogika.vsb.cz/backend/services"
	"gorm.io/gorm"
)

func (ts *testService) GetTestInstanceByID(
	dbRef *gorm.DB,
	courseID uint,
	testInstanceID uint,
	userID uint,
	userRole enums.CourseUserRoleEnum,
	filters *(func(*gorm.DB) *gorm.DB),
	full bool,
	isTutor bool,
	courseItemID *uint,
	participantID *uint,
) (*models.TestInstance, *common.ErrorResponse) {
	switch userRole {
	case enums.CourseUserRoleAdmin:
		return ts.testRepo.GetTestInstanceByID(dbRef, testInstanceID, userID, filters, full, isTutor, courseItemID, participantID)
	case enums.CourseUserRoleGarant:
		return ts.testRepo.GetTestInstanceByID(dbRef, testInstanceID, userID, filters, full, isTutor, courseItemID, participantID)
	case enums.CourseUserRoleTutor:
		testInstance, err := ts.testRepo.GetTestInstanceByID(dbRef, testInstanceID, userID, filters, full, isTutor, courseItemID, participantID)
		if err != nil {
			return nil, err
		}
		courseService := services.NewCourseService(repositories.NewCourseRepository())
		isTeached, _, err := courseService.IsStudentTeached(dbRef, courseID, userID, userRole, nil, testInstance.ParticipantID)
		if err != nil {
			return nil, err
		}
		if !isTeached {
			return nil, &common.ErrorResponse{
				Code:    403,
				Message: "Not enough permissions",
				Details: "Code: 115",
			}
		}
		return testInstance, nil
	default:
		return nil, &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
			Details: "Code: 116",
		}
	}
}
