package handlers

import (
	"bytes"
	"compress/gzip"
	"encoding/json"

	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
)

type TestInstanceGetRRWEBResponse struct {
	Events []json.RawMessage `json:"events"`
}

// @Summary Gets events associated with test instance
// @Tags Tests
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param instanceId path int true "ID of the corresponding test instance"
// @Success 200 {object} TestInstanceGetTelemetryResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/courses/{courseId}/tests/{courseItemId}/instance/{instanceId}/rrweb/{sessionToken} [GET]
func TestInstanceGetRRWEB(app *app.App, c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, params, _ := utils.GetRequestData[
		struct {
			CourseID     uint   `uri:"courseId" binding:"required"`
			CourseItemID uint   `uri:"courseItemId" binding:"required"`
			InstanceID   uint   `uri:"instanceId" binding:"required"`
			SessionToken string `uri:"sessionToken" binding:"required"`
		},
		any,
	](c)
	if err != nil {
		return err
	}

	// TODO validate from here
	courseItem, err := app.CourseItemSrv.GetCourseItemByID(initializers.DB, params.CourseID, params.CourseItemID, userData.ID, userRole, nil, false, nil)
	if err != nil {
		return err
	}
	if !courseItem.IsManagable {
		return &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
			Details: "Code: 76",
		}
	}

	testInstance, err := app.TestSrv.GetTestInstanceByID(initializers.DB, params.CourseID, params.InstanceID, userData.ID, userRole, nil, true, true, &courseItem.ID, nil)
	if err != nil {
		return err
	}

	var compressedEvents []models.TestInstanceRRWEB
	if err := initializers.DB.WithContext(c).
		Where("test_instance_id = ?", testInstance.ID).
		Where("page_token = ?", params.SessionToken).
		Order("timestamp ASC").
		Find(&compressedEvents).Error; err != nil {
		return &common.ErrorResponse{
			Code:    500,
			Message: "Failed to load RRWeb events",
		}
	}

	rawEvents := make([]json.RawMessage, 0)
	for _, event := range compressedEvents {
		// 1. Inicializace Gzip readeru
		gz, err := gzip.NewReader(bytes.NewReader(event.Data))
		if err != nil {
			// return nil, err
		}
		defer gz.Close()

		// 2. Dekódování přímo do slice RawMessage
		// Tady Go vezme JSON pole a každý jeho prvek uloží jako syrové bajty
		var rawItems []json.RawMessage
		err = json.NewDecoder(gz).Decode(&rawItems)
		if err != nil {
			// return nil, err
		}

		rawEvents = append(rawEvents, rawItems...)
	}

	c.JSON(200, TestInstanceGetRRWEBResponse{
		Events: rawEvents,
	})

	return nil
}
