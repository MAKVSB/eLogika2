package handlers

import (
	"encoding/json"
	"time"

	"elogika.vsb.cz/backend/auth"
	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/modules/tests/dtos"
	"elogika.vsb.cz/backend/repositories"
	services_course_item "elogika.vsb.cz/backend/services/courseItem"
	services_test "elogika.vsb.cz/backend/services/test"
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type TestInstanceTutorSaveRequest struct {
	Questions         []*services_test.TestInstanceQuestionUpdateRequest `json:"questions" binding:"required"`
	BonusPoints       float64                                            `json:"bonusPoints"`
	BonusPointsReason string                                             `json:"bonusPointsReason"`
}

type TestInstanceTutorSaveResponse struct {
	InstanceData dtos.TestInstanceDTO `json:"instanceData"`
}

// @Summary Saves test instance for user by tutor (advanced options)
// @Tags Tests
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param courseId path int true "ID of the corresponding course"
// @Param body body TestInstanceTutorSaveRequest true "Ability to filter results"
// @Success 200 {object} TestInstanceTutorSaveResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/courses/{courseId}/tests/{courseItemId}/instance/{instanceId}/tutorsave [put]
func TestInstanceTutorSave(c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, params, reqData := utils.GetRequestData[
		struct {
			CourseID     uint `uri:"courseId" binding:"required"`
			CourseItemID uint `uri:"courseItemId" binding:"required"`
			InstanceID   uint `uri:"instanceId" binding:"required"`
		},
		TestInstanceTutorSaveRequest,
	](c)
	if err != nil {
		return err
	}

	// TODO validate from here

	// Check role validity
	if err := auth.GetClaimCourseRole(userData, params.CourseID, userRole); err != nil {
		return err
	}

	// Check if tutor/garant can view/modify courseItem
	courseItemService := services_course_item.NewCourseItemService(repositories.NewCourseItemRepository())
	courseItem, err := courseItemService.GetCourseItemByID(initializers.DB, params.CourseID, params.CourseItemID, userData.ID, userRole, nil, false, nil)
	if err != nil {
		return err
	}
	if !courseItem.IsManagable {
		return &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
		}
	}

	transaction := initializers.DB.Begin()

	testService := services_test.NewTestService(repositories.NewTestRepository())
	testInstance, err := testService.GetTestInstanceByID(initializers.DB, params.CourseID, params.InstanceID, userData.ID, userRole, nil, true, true, &courseItem.ID, nil)
	if err != nil {
		transaction.Rollback()
		return err
	}

	timeNow := time.Now()

	switch testInstance.Form {
	case enums.TestInstanceFormOffline:
		testInstance.StartedAt = &testInstance.Term.ActiveFrom
		testInstance.EndsAt = &testInstance.Term.ActiveTo
		testInstance.EndedAt = &testInstance.Term.ActiveTo
		testInstance.State = enums.TestInstanceStateFinished
	case enums.TestInstanceFormOnline:
		if (testInstance.State == enums.TestInstanceStateExpired || testInstance.State == enums.TestInstanceStateReady) && timeNow.After(testInstance.Term.ActiveTo) {
			testInstance.State = enums.TestInstanceStateFinished
			testInstance.StartedAt = &timeNow
			testInstance.EndsAt = &timeNow
			testInstance.EndedAt = &timeNow
		}
	}

	// Save bonus points
	err = saveBonusPoints(transaction, testInstance, reqData, userData.ID)
	if err != nil {
		return err
	}

	for _, rd_q := range reqData.Questions {
		// Saves current answer to DB and calculates partial points
		err = testService.UpdateTestQuestion(transaction, testInstance, rd_q, userData.ID, true)
		if err != nil {
			return err
		}
	}

	// Sums all partial points
	err = testService.EvaluateInstance(transaction, testInstance.ID, nil, true)
	if err != nil {
		return err
	}

	if err := transaction.Save(&testInstance).Error; err != nil {
		transaction.Rollback()
		return &common.ErrorResponse{
			Code:    500,
			Message: "Failed to save answers for question",
			Details: err.Error(),
		}
	}

	err = courseItemService.RepickAllResults(transaction, params.CourseID, testInstance.ParticipantID)
	if err != nil {
		transaction.Rollback()
		return err
	}

	if err := transaction.Commit().Error; err != nil {
		transaction.Rollback()
		return &common.ErrorResponse{
			Code:    500,
			Message: "Failed to commit changes",
			Details: err.Error(),
		}
	}
	testInstance, err = testService.GetTestInstanceByID(initializers.DB, params.CourseID, params.InstanceID, userData.ID, userRole, nil, true, true, &courseItem.ID, nil)
	if err != nil {
		return err
	}

	c.JSON(200, TestInstanceTutorSaveResponse{
		InstanceData: dtos.TestInstanceDTO{}.From(
			testInstance,
			true,
		),
	})

	return nil
}

func saveBonusPoints(dbRef *gorm.DB, testInstance *models.TestInstance, reqData *TestInstanceTutorSaveRequest, userId uint) *common.ErrorResponse {
	// Save bonus points
	if testInstance.Result.BonusPoints != reqData.BonusPoints || testInstance.Result.BonusPointsReason != reqData.BonusPointsReason {
		data := map[string]interface{}{
			"points": reqData.BonusPoints,
			"reason": reqData.BonusPointsReason,
		}
		rawData, _ := json.Marshal(data)

		if err := dbRef.Save(&models.TestInstanceEvent{
			TestInstanceID: testInstance.ID,
			UserID:         userId,
			OccuredAt:      time.Now(),
			ReceivedAt:     time.Now(),
			EventSource:    enums.TestInstanceEventSourceServer,
			EventType:      enums.TestInstanceEventTypeBonusPointsModified,
			EventData:      rawData,
		}).Error; err != nil {
			return &common.ErrorResponse{
				Code:    500,
				Message: "Failed to commit changes",
				Details: err.Error(),
			}
		}
	}
	testInstance.Result.BonusPoints = reqData.BonusPoints
	testInstance.Result.BonusPointsReason = reqData.BonusPointsReason

	if err := dbRef.Save(&testInstance.Result).Error; err != nil {
		return &common.ErrorResponse{
			Code:    500,
			Message: "Failed to save bonus points",
			Details: err.Error(),
		}
	}

	return nil
}
