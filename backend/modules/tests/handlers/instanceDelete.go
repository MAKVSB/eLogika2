package handlers

import (
	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/initializers"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type TestInstanceDeleteResponse struct {
	Success bool `json:"success"`
}

// @Summary Deletes test instance and its result
// @Tags Tests
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param courseId path int true "ID of the corresponding course"
// @Param instanceId path int true "ID of the corresponding test instance"
// @Success 200 {object} TestInstanceDeleteResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/courses/{courseId}/tests/{courseItemId}/instance/{instanceId} [delete]
func TestInstanceDelete(app *app.App, c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, params, _ := utils.GetRequestData[
		struct {
			CourseID     uint `uri:"courseId" binding:"required"`
			CourseItemID uint `uri:"courseItemId" binding:"required"`
			InstanceID   uint `uri:"instanceId" binding:"required"`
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
			Details: "Code: 74",
		}
	}

	if err := utils.Transaction(initializers.DB, func(tx *gorm.DB) error {
		modifier := func(db *gorm.DB) *gorm.DB {
			return db.Preload("Result")
		}
		testInstance, err := app.TestSrv.GetTestInstanceByID(tx, params.CourseID, params.InstanceID, userData.ID, userRole, &modifier, false, false, &params.CourseItemID, nil)
		if err != nil {
			return err
		}

		if err := tx.
			Delete(&testInstance.Result).Error; err != nil {
			return &common.ErrorResponse{
				Code:    403,
				Message: "Failed to delete instance result",
			}
		}

		if err := tx.
			Delete(&testInstance).Error; err != nil {
			return &common.ErrorResponse{
				Code:    403,
				Message: "Failed to delete instance",
			}
		}

		err = app.CourseItemSrv.RepickAllResults(tx, params.CourseID, testInstance.ParticipantID)
		if err != nil {
			return err
		}

		return nil
	}); err != nil {
		return err
	}

	c.JSON(200, TestInstanceDeleteResponse{
		Success: true,
	})

	return nil
}
