package handlers

import (
	"strconv"
	"time"

	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/activities/dtos"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/utils"
	"elogika.vsb.cz/backend/utils/tiptap"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ActivityInstanceSaveRequest struct {
	Points            *float64              `json:"points"`
	Content           *models.TipTapContent `json:"content"`
	BonusPoints       *float64              `json:"bonusPoints"`
	BonusPointsReason *string               `json:"bonusPointsReason"`
}

type ActivityInstanceSaveResponse struct {
	InstanceData dtos.ActivityInstanceDTO `json:"instanceData" binding:"required"`
}

// @Summary Saves test instance
// @Tags Activities
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param courseId path int true "ID of the corresponding course"
// @Param instanceId path int true "ID of the instance"
// @Param body body ActivityInstanceSaveRequest true "Ability to filter results"
// @Success 200 {object} ActivityInstanceSaveResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/courses/{courseId}/activities/{instanceId} [put]
func ActivityInstanceSave(app *app.App, c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, params, reqData := utils.GetRequestData[
		struct {
			CourseID   uint `uri:"courseId" binding:"required"`
			InstanceID uint `uri:"instanceId" binding:"required"`
		},
		ActivityInstanceSaveRequest,
	](c)
	if err != nil {
		return err
	}

	// TODO validate from here
	editable := false
	if err := utils.Transaction(initializers.DB, func(tx *gorm.DB) error {
		activityInstance, err := app.ActivitySrv.GetActivityInstanceByID(tx, params.CourseID, params.InstanceID, userData.ID, userRole, nil, true)
		if err != nil {
			return err
		}

		switch userRole {
		case enums.CourseUserRoleAdmin, enums.CourseUserRoleGarant, enums.CourseUserRoleTutor:
			editable = false
			err = elevatedSave(app, tx, activityInstance, reqData, userRole, params.CourseID, userData.ID)
			if err != nil {
				return err
			}
		case enums.CourseUserRoleStudent:
			editable = true
			err = studentSave(tx, activityInstance, reqData, userData.ID)
			if err != nil {
				return err
			}
		default:
			return &common.ErrorResponse{
				Code:    403,
				Message: "Not enough permissions",
				Details: "Code: 8",
			}
		}
		return nil
	}); err != nil {
		return err
	}

	activityInstance, err := app.ActivitySrv.GetActivityInstanceByID(initializers.DB, params.CourseID, params.InstanceID, userData.ID, userRole, nil, true)
	if err != nil {
		return err
	}

	filesToken, err := utils.GetFilesToken(c, userData.ID, activityInstance.ContentFiles)
	if err != nil {
		return err
	}

	c.JSON(200, ActivityInstanceSaveResponse{
		InstanceData: dtos.ActivityInstanceDTO{}.From(activityInstance, filesToken, editable),
	})

	return nil
}

func elevatedSave(app *app.App, dbRef *gorm.DB, activityInstance *models.ActivityInstance, reqData *ActivityInstanceSaveRequest, userRole enums.CourseUserRoleEnum, courseId uint, userId uint) *common.ErrorResponse {
	courseItem, err := app.CourseItemSrv.GetCourseItemByID(dbRef, courseId, activityInstance.CourseItemID, userId, userRole, nil, false, nil)
	if err != nil {
		return err
	}
	if !courseItem.IsManagable {
		return &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permission for this item",
		}
	}

	if reqData.Points == nil {
		return &common.ErrorResponse{
			Code:    409,
			Message: "Points must be assigned",
			FormErrors: common.ErrorObject{
				"points": "Points must be assigned",
			},
		}
	}

	if *reqData.Points > float64(courseItem.PointsMax) {
		return &common.ErrorResponse{
			Code:    409,
			Message: "Points cannot be larger than " + strconv.Itoa(int(courseItem.PointsMax)),
			FormErrors: common.ErrorObject{
				"points": "Points cannot be larger than " + strconv.Itoa(int(courseItem.PointsMax)),
			},
		}
	}

	if reqData.Content != nil {
		err := tiptap.FindAndSaveRelations(dbRef, userId, reqData.Content, &activityInstance, "ContentFiles")
		if err != nil {
			return err
		}
		activityInstance.Content = reqData.Content

		if err := dbRef.Save(&activityInstance).Error; err != nil {
			return &common.ErrorResponse{
				Code:    500,
				Message: "Failed to result for activity",
				Details: err.Error(),
			}
		}
	}

	if reqData.Points != nil && reqData.BonusPoints != nil && reqData.BonusPointsReason != nil {
		if *reqData.Points+*reqData.BonusPoints > float64(courseItem.PointsMax) {
			return &common.ErrorResponse{
				Code:    500,
				Message: "Failed to result for activity",
				Details: "Points cannot be larger than maximum",
			}
		}

		activityInstance.Result.Points = *reqData.Points
		activityInstance.Result.BonusPoints = *reqData.BonusPoints
		activityInstance.Result.BonusPointsReason = *reqData.BonusPointsReason
		activityInstance.Result.PointsTotal = activityInstance.Result.Points + activityInstance.Result.BonusPoints
		activityInstance.Result.UpdatedByID = &userId
		activityInstance.Result.Final = true
		if err := dbRef.Save(&activityInstance.Result).Error; err != nil {
			return &common.ErrorResponse{
				Code:    500,
				Message: "Failed to result for activity",
				Details: err.Error(),
			}
		}
	} else {
		return &common.ErrorResponse{
			Code:    422,
			Message: "Points not specified and is required",
		}
	}

	err = app.CourseItemSrv.RepickAllResults(dbRef, courseId, activityInstance.ParticipantID)
	if err != nil {
		return err
	}

	return nil
}

func studentSave(dbRef *gorm.DB, activityInstance *models.ActivityInstance, reqData *ActivityInstanceSaveRequest, userId uint) *common.ErrorResponse {
	if activityInstance.ParticipantID != userId {
		return &common.ErrorResponse{
			Code:    403,
			Message: "User cannot modify this instance",
		}
	}

	if activityInstance.Term.ActiveTo.Before(time.Now()) {
		return &common.ErrorResponse{
			Code:    409,
			Message: "Time expired",
		}
	}

	// User is student
	if reqData.Content != nil {
		err := tiptap.FindAndSaveRelations(dbRef, userId, reqData.Content, &activityInstance, "ContentFiles")
		if err != nil {
			return err
		}
		activityInstance.Content = reqData.Content

		if err := dbRef.Save(&activityInstance).Error; err != nil {
			return &common.ErrorResponse{
				Code:    500,
				Message: "Failed to result for activity",
				Details: err.Error(),
			}
		}
	} else {
		return &common.ErrorResponse{
			Code:    422,
			Message: "Content not specified and is required",
		}
	}
	return nil
}
