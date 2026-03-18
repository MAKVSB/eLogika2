package handlers

import (
	"time"

	"elogika.vsb.cz/backend/auth"
	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/activities/dtos"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/repositories"
	"elogika.vsb.cz/backend/services"
	services_course_item "elogika.vsb.cz/backend/services/courseItem"
	"elogika.vsb.cz/backend/utils"
	"elogika.vsb.cz/backend/utils/tiptap"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ActivityInstanceSaveRequest struct {
	Points  *float64              `json:"points"`
	Content *models.TipTapContent `json:"content"`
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
func ActivityInstanceSave(c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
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

	// Check role validity
	if err := auth.GetClaimCourseRole(userData, params.CourseID, userRole); err != nil {
		return err
	}

	// TODO validate from here

	transaction := initializers.DB.Begin()

	activityService := services.NewActivityService(repositories.NewActivityRepository())
	activityInstance, err := activityService.GetActivityInstanceByID(transaction, params.CourseID, params.InstanceID, userData.ID, userRole, nil, true)
	if err != nil {
		return err
	}

	editable := false

	switch userRole {
	case enums.CourseUserRoleAdmin, enums.CourseUserRoleGarant, enums.CourseUserRoleTutor:
		editable = false
		err = elevatedSave(transaction, activityInstance, reqData, userRole, params.CourseID, userData.ID)
		if err != nil {
			transaction.Rollback()
			return err
		}
	case enums.CourseUserRoleStudent:
		editable = true
		err = studentSave(transaction, activityInstance, reqData, userData.ID)
		if err != nil {
			transaction.Rollback()
			return err
		}
	default:
		transaction.Rollback()
		return &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
		}
	}

	if err := transaction.Commit().Error; err != nil {
		transaction.Rollback()
		return &common.ErrorResponse{
			Code:    500,
			Message: "Failed to commit changes",
			Details: err.Error(),
		}
	}

	// Fetch updated data
	if err := initializers.DB.
		InnerJoins("Term").
		InnerJoins("CourseItem").
		InnerJoins("CourseItem.ActivityDetail").
		InnerJoins("Result").
		First(&activityInstance, params.InstanceID).Error; err != nil {
		return &common.ErrorResponse{
			Code:    404,
			Message: "Failed to fetch updated activity instance",
			Details: err.Error(),
		}
	}

	c.JSON(200, ActivityInstanceSaveResponse{
		InstanceData: dtos.ActivityInstanceDTO{}.From(activityInstance, editable),
	})

	return nil
}

func elevatedSave(dbRef *gorm.DB, activityInstance *models.ActivityInstance, reqData *ActivityInstanceSaveRequest, userRole enums.CourseUserRoleEnum, courseId uint, userId uint) *common.ErrorResponse {
	courseItemServ := services_course_item.NewCourseItemService(repositories.NewCourseItemRepository())
	courseItem, err := courseItemServ.GetCourseItemByID(dbRef, courseId, activityInstance.CourseItemID, userId, userRole, nil, false, nil)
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
			Message: "Points cannot be larger than maxPoints",
			FormErrors: common.ErrorObject{
				"points": "Points cannot be larger than maxPoints",
			},
		}
	}

	if reqData.Points != nil {
		activityInstance.Result.Points = *reqData.Points
		activityInstance.Result.UpdatedByID = &userId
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

	courseItemService := services_course_item.NewCourseItemService(repositories.NewCourseItemRepository())
	err = courseItemService.RepickAllResults(dbRef, courseId, activityInstance.ParticipantID)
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
