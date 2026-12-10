package handlers

import (
	"encoding/json"
	"time"

	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/repositories"
	services_course_item "elogika.vsb.cz/backend/services/courseItem"
	services_test "elogika.vsb.cz/backend/services/test"
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
)

type TestInstanceFinishRequest struct {
	Questions []*services_test.TestInstanceQuestionUpdateRequest `json:"questions" binding:"required"`
}

type TestInstanceFinishResponse struct {
}

// @Summary Finishes test instance for user
// @Tags Tests
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param courseId path int true "ID of the corresponding course"
// @Param body body TestInstanceFinishRequest true "Ability to filter results"
// @Success 200 {object} TestInstanceFinishResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/tests/{instanceId}/finish [put]
func TestInstanceFinish(c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, params, reqData := utils.GetRequestData[
		struct {
			InstanceID uint `uri:"instanceId" binding:"required"`
		},
		TestInstanceFinishRequest,
	](c)
	if err != nil {
		return err
	}

	// TODO validate from here

	nowTime := time.Now()

	if userRole != enums.CourseUserRoleStudent {
		return &common.ErrorResponse{
			Code:    403,
			Message: "User is not a student",
		}
	}

	transaction := initializers.DB.Begin()
	var testInstance *models.TestInstance
	if err := transaction.
		Preload("Test").
		Where("participant_id = ?", userData.ID).
		Where("state = ?", enums.TestInstanceStateActive).
		First(&testInstance, params.InstanceID).Error; err != nil {
		transaction.Rollback()
		return &common.ErrorResponse{
			Code:    404,
			Message: "Failed to fetch test instance",
			Details: err.Error(),
		}
	}

	var courseItem *models.CourseItem
	if err := transaction.
		InnerJoins("TestDetail").
		First(&courseItem, testInstance.CourseItemID).Error; err != nil {
		transaction.Rollback()
		return &common.ErrorResponse{
			Code:    404,
			Message: "Failed to fetch test instance",
			Details: err.Error(),
		}
	}

	if courseItem.TestDetail.IPRanges != "" {
		if !utils.IsIPAllowed(courseItem.TestDetail.IPRanges, c.ClientIP()) {
			transaction.Rollback()
			if err := initializers.DB.Create(&models.TestInstanceEvent{
				TestInstanceID: params.InstanceID,
				UserID:         userData.ID,
				OccuredAt:      nowTime,
				ReceivedAt:     nowTime,
				EventSource:    enums.TestInstanceEventSourceServer,
				EventType:      enums.TestInstanceEventTypeInvalidIP,
				EventData:      json.RawMessage(c.ClientIP()),
			}).Error; err != nil {
				return &common.ErrorResponse{
					Code:    500,
					Message: "Failed to insert log report",
				}
			}
			return &common.ErrorResponse{
				Code:    403,
				Message: "IP is not in range of allowed IPs",
			}
		}
	}

	if testInstance.IsExpired(time.Now()) {
		transaction.Rollback()
		return &common.ErrorResponse{
			Code:    403,
			Message: "Time expired",
		}
	}

	testService := services_test.NewTestService(repositories.NewTestRepository(), services_course_item.NewCourseItemService(repositories.NewCourseItemRepository()))

	for _, rd_q := range reqData.Questions {
		// Saves current answer to DB and calculates partial points
		err = testService.UpdateTestQuestion(transaction, testInstance, rd_q, userData.ID, false)
		if err != nil {
			transaction.Rollback()
			return err
		}
	}

	// Sums all partial points
	_, _, err = testService.EvaluateInstance(transaction, testInstance.ID, nil, true)
	if err != nil {
		transaction.Rollback()
		return err
	}

	// TODO make sure points are not visible when instance active

	testInstance.State = enums.TestInstanceStateFinished
	testInstance.EndedAt = &nowTime

	if err := transaction.Save(&testInstance).Error; err != nil {
		transaction.Rollback()
		return &common.ErrorResponse{
			Code:    500,
			Message: "Failed to save answers for question",
			Details: err.Error(),
		}
	}

	if err := transaction.Commit().Error; err != nil {
		transaction.Rollback()
		return &common.ErrorResponse{
			Code:    500,
			Message: "Failed to commit changes",
		}
	}

	courseItemService := services_course_item.NewCourseItemService(repositories.NewCourseItemRepository())
	err = courseItemService.RepickAllResults(initializers.DB, courseItem.CourseID, testInstance.ParticipantID)
	if err != nil {
		return err
	}

	c.JSON(200, TestInstanceFinishResponse{})

	return nil
}
