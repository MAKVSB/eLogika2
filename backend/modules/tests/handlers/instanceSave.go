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

type TestInstanceSaveRequest struct {
	services_test.TestInstanceQuestionUpdateRequest
	SessionToken string `json:"sessionToken"`
}

type TestInstanceSaveResponse struct {
	Success        bool `json:"success"`
	InvalidSession bool `json:"invalidSession"`
}

// @Summary Starts test instance for user
// @Tags Tests
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param courseId path int true "ID of the corresponding course"
// @Param body body TestInstanceSaveRequest true "Ability to filter results"
// @Success 200 {object} TestInstanceSaveResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/tests/{instanceId}/save [put]
func TestInstanceSave(c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, params, reqData := utils.GetRequestData[
		struct {
			InstanceID uint `uri:"instanceId" binding:"required"`
		},
		TestInstanceSaveRequest,
	](c)
	if err != nil {
		return err
	}

	// TODO validate from here

	if userRole != enums.CourseUserRoleStudent {
		return &common.ErrorResponse{
			Code:    403,
			Message: "User is not a student",
		}
	}

	nowTime := time.Now()

	transaction := initializers.DB.Begin()

	var testInstance *models.TestInstance
	if err := transaction.
		Where("participant_id = ?", userData.ID).
		Where("state = ?", enums.TestInstanceStateActive).
		InnerJoins("Test").
		First(&testInstance, params.InstanceID).Error; err != nil {
		transaction.Rollback()
		return &common.ErrorResponse{
			Code:    404,
			Message: "Failed to fetch test instance",
			Details: err.Error(),
		}
	}

	if reqData.SessionToken == "" || reqData.SessionToken != testInstance.LastSessionToken {
		if err := initializers.DB.Create(&models.TestInstanceEvent{
			TestInstanceID: params.InstanceID,
			UserID:         userData.ID,
			OccuredAt:      nowTime,
			ReceivedAt:     nowTime,
			EventSource:    enums.TestInstanceEventSourceServer,
			EventType:      enums.TestInstanceEventTypeSessionClash,
			EventData:      json.RawMessage(c.ClientIP()),
		}).Error; err != nil {
			return &common.ErrorResponse{
				Code:    500,
				Message: "Failed to insert log report",
			}
		}
		c.JSON(200, TestInstanceSaveResponse{
			Success:        false,
			InvalidSession: true,
		})
		return nil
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
	// Saves current answer to DB and calculates partial points
	err = testService.UpdateTestQuestion(transaction, testInstance, &reqData.TestInstanceQuestionUpdateRequest, userData.ID, false)
	if err != nil {
		return err
	}

	// Sums all partial points
	_, _, err = testService.EvaluateInstance(transaction, testInstance.ID, nil, false)
	if err != nil {
		return err
	}

	// TODO make sure point are not visible when instance active

	if err := transaction.Commit().Error; err != nil {
		transaction.Rollback()
		return &common.ErrorResponse{
			Code:    500,
			Message: "Failed to commit changes",
		}
	}

	c.JSON(200, TestInstanceSaveResponse{
		Success:        true,
		InvalidSession: false,
	})

	return nil
}
