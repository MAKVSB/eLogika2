package handlers

import (
	"io"
	"strconv"

	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// type TestInstanceEventData struct {
// 	OccuredAt time.Time                       `json:"occuredAt"`
// 	EventType enums.TestInstanceEventTypeEnum `json:"eventType"`
// 	EventData json.RawMessage                 `json:"eventData"`
// 	PageID    string                          `json:"pageId"`
// }

type TestInstanceRRWEBRequest struct {
	Events    string `json:"events"`
	PageToken string `json:"pageToken"`
}

type TestInstanceRRWEBResponse struct {
	Success bool `json:"success"`
}

// @Summary Saves telemetry for online test
// @Tags Tests
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param courseId path int true "ID of the corresponding course"
// @Param body body TestInstanceTelemetryRequest true "Ability to filter results"
// @Success 200 {object} TestInstanceTelemetryResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/tests/{instanceId}/telemetry [put]
func TestInstanceRRWEB(c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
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
			Code:    403,
			Message: "User is not a student",
		}
	}

	// Convert to gorm struct
	c.Request.ParseMultipartForm(10 << 20) // 10MB limit
	pageToken := c.Request.FormValue("pageToken")
	userId, _ := strconv.Atoi(c.Request.FormValue("userId"))

	// 3. Get Binary Payload
	file, _, _ := c.Request.FormFile("payload")
	compressedBytes, _ := io.ReadAll(file)

	event := models.TestInstanceRRWEB{
		TestInstanceID: params.InstanceID,
		UserID:         uint(userId),
		Data:           compressedBytes,
		PageToken:      pageToken,
	}

	if err := utils.Transaction(initializers.DB, func(tx *gorm.DB) error {
		if err := tx.Create(&event).Error; err != nil {
			return &common.ErrorResponse{
				Code:    500,
				Message: "Failed to save events to database",
				Details: err.Error(),
			}
		}
		return nil
	}); err != nil {
		return err
	}

	c.JSON(200, TestInstanceRRWEBResponse{
		Success: true,
	})

	return nil
}
