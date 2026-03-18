package services_test

import (
	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/repositories"
	"gorm.io/gorm"
)

type TestService struct {
	testRepo *repositories.TestRepository
}

func NewTestService(repo *repositories.TestRepository) *TestService {
	return &TestService{testRepo: repo}
}

func (ts *TestService) GetStudentOnlineInstances(
	dbRef *gorm.DB,
	studentId uint,
) ([]*models.TestInstance, *common.ErrorResponse) {
	var instances []*models.TestInstance

	if err := dbRef.
		InnerJoins("Term").
		InnerJoins("CourseItem").
		Where("state = ? or state = ?", enums.TestInstanceStateReady, enums.TestInstanceStateActive).
		Where("form = ?", enums.TestInstanceFormOnline).
		Where("participant_id = ?", studentId).
		Find(&instances).Error; err != nil {
		return nil, &common.ErrorResponse{
			Code:    500,
			Message: "Failed to load active or ready instances",
		}
	}

	return instances, nil
}

func (ts *TestService) CheckAnotherInstanceNotRunning(
	dbRef *gorm.DB,
	courseItemId uint,
	studentId uint,
) (bool, *common.ErrorResponse) {
	var instances int64

	if err := dbRef.
		Model(&models.TestInstance{}).
		Where("course_item_id = ?", courseItemId).
		Where("state = ? or state = ?", enums.TestInstanceStateReady, enums.TestInstanceStateActive).
		Where("form = ?", enums.TestInstanceFormOnline).
		Where("participant_id = ?", studentId).
		Count(&instances).Error; err != nil {
		return false, &common.ErrorResponse{
			Code:    500,
			Message: "Failed to load active or ready instances",
		}
	}

	return instances == 0, nil
}

func (ts *TestService) ListPractiseTests(
	dbRef *gorm.DB,
	courseId uint,
	studentId uint,
) ([]*models.CourseItem, *common.ErrorResponse) {
	courseRepo := repositories.NewCourseRepository()

	tutorIds, err := courseRepo.GetStudentTutorIds(dbRef, courseId, studentId)
	if err != nil {
		return nil, err
	}

	var practiseTestItems []*models.CourseItem
	if err := dbRef.
		Model(&models.CourseItem{}).
		Where(
			"created_by_role = ? OR (created_by_role = ? and created_by_id in ?)",
			enums.CourseUserRoleGarant,
			enums.CourseUserRoleTutor,
			tutorIds,
		).
		Where("type = ?", enums.CourseItemTypeTest).
		InnerJoins("TestDetail", dbRef.Where("test_type = ?", enums.QuestionTypePractise)).
		Where("course_id = ?", courseId).
		Find(&practiseTestItems).Error; err != nil {
		return nil, &common.ErrorResponse{
			Code:    500,
			Message: "Failed to load active or ready instances",
		}
	}

	return practiseTestItems, nil
}
