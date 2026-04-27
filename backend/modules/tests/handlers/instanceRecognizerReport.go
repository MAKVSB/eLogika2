package handlers

import (
	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
)

type TestInstanceRecognizerReportResponse struct {
	Success bool `json:"success"`
}

// @Summary Starts test instance for user
// @Tags Tests
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param courseId path int true "ID of the corresponding course"
// @Success 200 {object} TestInstanceRecognizerReportResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/tests/{instanceId}/save [put]
func RecognizerReport(app *app.App, c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, params, _ := utils.GetRequestData[
		struct {
			InstanceID uint `uri:"instanceId" binding:"required"`
		},
		any,
	](c)
	if err != nil {
		return err
	}

	// TODO validate from here

	if userRole != enums.CourseUserRoleStudent {
		return &common.ErrorResponse{
			Code:    401,
			Message: "User is not a student",
		}
	}

	var testInstance *models.TestInstance
	if err := initializers.DB.
		Where("test_instances.participant_id = ?", userData.ID).
		InnerJoins("Term").
		InnerJoins("Term.Course").
		InnerJoins("Participant").
		InnerJoins("CourseItem").
		First(&testInstance, params.InstanceID).Error; err != nil {
		return &common.ErrorResponse{
			Code:    404,
			Message: "Failed to fetch test instance",
			Details: err.Error(),
		}
	}

	notification, err2 := models.CreateNotification(
		testInstance.Term.CreatedByID,
		enums.NotificationEventRecognizerReport,
		enums.NotificationEventRecognizerReportData{
			StudentName:    testInstance.Participant.FullName(),
			CourseID:       testInstance.Term.Course.ID,
			CourseName:     testInstance.Term.Course.Name,
			CourseItemID:   testInstance.CourseItemID,
			CourseItemName: testInstance.CourseItem.Name,
			TermName:       testInstance.Term.Name,
			TestID:         testInstance.TestID,
			TestInstanceID: testInstance.ID,
		},
	)
	if err2 != nil {
		return &common.ErrorResponse{
			Code:    500,
			Message: "Failed to send notification",
		}
	}
	err2 = app.NotificationSrv.SendNotificationAsync(initializers.DB, notification)
	if err2 != nil {
		return &common.ErrorResponse{
			Code:    500,
			Message: "Failed to send notification",
		}
	}

	c.JSON(200, TestInstanceRecognizerReportResponse{
		Success: true,
	})

	return nil
}
