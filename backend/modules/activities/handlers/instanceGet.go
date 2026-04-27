package handlers

import (
	"time"

	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/modules/activities/dtos"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
)

type ActivityInstanceGetResponse struct {
	InstanceData dtos.ActivityInstanceDTO `json:"instanceData"`
}

// @Summary Starts activity instance for user
// @Tags Activities
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param courseId path int true "ID of the corresponding course"
// @Param instanceId path int true "ID of the corresponding test instance"
// @Success 200 {object} ActivityInstanceGetResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/courses/{courseId}/activities/{instanceId} [get]
func ActivityInstanceGet(app *app.App, c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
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

	editable := true

	courseItem, err := app.CourseItemSrv.GetCourseItemByID(initializers.DB, params.CourseID, activityInstance.CourseItemID, userData.ID, userRole, nil, false, nil)
	if err != nil {
		return err
	}

	// Check if tutor/garant can view/modify courseItem
	switch userRole {
	case enums.CourseUserRoleAdmin, enums.CourseUserRoleGarant, enums.CourseUserRoleTutor:
		if !courseItem.IsManagable {
			return &common.ErrorResponse{
				Code:    403,
				Message: "Not enough permission for this item",
			}
		}
	case enums.CourseUserRoleStudent:
		if activityInstance.ParticipantID != userData.ID {
			return &common.ErrorResponse{
				Code:    403,
				Message: "Not enough permissions",
			}
		}
		if activityInstance.Term.ActiveTo.Compare(time.Now()) < 0 {
			editable = false
		}
	default:
		return &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
		}
	}

	filesToken, err := utils.GetFilesToken(c, userData.ID, activityInstance.ContentFiles)
	if err != nil {
		return err
	}

	c.JSON(200, ActivityInstanceGetResponse{
		InstanceData: dtos.ActivityInstanceDTO{}.From(activityInstance, filesToken, editable),
	})
	return nil
}
