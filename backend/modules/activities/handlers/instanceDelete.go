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

type ActivityInstanceDeleteResponse struct {
	Success bool `json:"success"`
}

// @Summary Deletes test instance and its result
// @Tags Tests
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param courseId path int true "ID of the corresponding course"
// @Param instanceId path int true "ID of the corresponding test instance"
// @Success 200 {object} TestGeneratorResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/courses/{courseId}/activities/instance/{instanceId} [delete]
func ActivityInstanceDelete(app *app.App, c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, params, _ := utils.GetRequestData[
		struct {
			CourseID   uint `uri:"courseId" binding:"required"`
			InstanceID uint `uri:"instanceId" binding:"required"`
		},
		any,
	](c)
	if err != nil {
		return err
	}

	// TODO validate from here

	activityInstance, err := app.ActivitySrv.GetActivityInstanceByID(initializers.DB, params.CourseID, params.InstanceID, userData.ID, userRole, nil, true)
	if err != nil {
		return err
	}

	// Check if tutor/garant can view/modify courseItem
	err = utils.Transaction(initializers.DB, func(tx *gorm.DB) error {
		courseItem, err := app.CourseItemSrv.GetCourseItemByID(tx, params.CourseID, activityInstance.CourseItemID, userData.ID, userRole, nil, false, nil)
		if err != nil {
			return err
		}
		if !courseItem.IsManagable {
			return &common.ErrorResponse{
				Code:    403,
				Message: "Not enough permissions",
				Details: "Code: 3",
			}
		}

		if err := tx.
			Delete(&activityInstance.Result).Error; err != nil {
			return &common.ErrorResponse{
				Code:    403,
				Message: "Failed to delete instance result",
			}
		}

		if err := tx.
			Delete(&activityInstance).Error; err != nil {
			return &common.ErrorResponse{
				Code:    403,
				Message: "Failed to delete instance",
			}
		}

		return nil
	})
	if err != nil {
		return err
	}

	c.JSON(200, ActivityInstanceDeleteResponse{
		Success: true,
	})

	return nil
}
