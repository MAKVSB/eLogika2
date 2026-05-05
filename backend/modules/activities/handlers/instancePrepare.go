package handlers

import (
	"time"

	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/repositories"
	"elogika.vsb.cz/backend/services"
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ActivityInstancePrepareRequest struct {
	TermID       uint `json:"termId" uri:"termId" binding:"required"`             // TODO check that user has permission for this term
	CourseItemID uint `json:"courseItemId" uri:"courseItemId" binding:"required"` // TODO check that user has permission for this term
}

type ActivityInstancePrepareResponse struct {
	InstanceID uint `json:"instanceId"`
}

// @Summary Starts activity instance for user
// @Tags Activities
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param courseId path int true "ID of the corresponding course"
// @Param body body TestGeneratorRequest true "Ability to filter results"
// @Success 200 {object} ActivityInstancePrepareResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/courses/{courseId}/activities/start [get]
func ActivityInstancePrepare(app *app.App, c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, params, reqData := utils.GetRequestData[
		struct {
			CourseID uint `uri:"courseId" binding:"required"`
		},
		ActivityInstancePrepareRequest,
	](c)
	if err != nil {
		return err
	}

	// TODO validate from here

	if userRole != enums.CourseUserRoleStudent {
		return &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
		}
	}

	var activityInstance *models.ActivityInstance
	if err := utils.Transaction(initializers.DB, func(tx *gorm.DB) error {
		var term *models.Term
		if err := tx.
			Joins("Joined", tx.Where("Joined.user_id = ?", userData.ID)).
			Where("Joined.id IS NOT NULL or terms.requires_sign = ?", false).
			First(&term, reqData.TermID).Error; err != nil {
			return &common.ErrorResponse{
				Code:    404,
				Message: "Failed to fetch term",
				Details: err.Error(),
			}
		}

		if !term.RequiresSign && term.Joined == nil {
			termSrv := services.NewTermService(repositories.NewTermRepository())
			_, err = termSrv.JoinStudent(tx, term, userData.ID, false, userData.ID, userRole)
			if err != nil {
				return err
			}
		}

		itemTree, err := app.CourseItemSrv.LoadTree(tx, params.CourseID, term.CourseItemID, userData.ID, userRole, nil, nil)
		if err != nil {
			return err
		}

		courseItem := app.CourseItemSrv.FindInTree(itemTree, reqData.CourseItemID)
		if courseItem == nil {
			return &common.ErrorResponse{
				Code:    404,
				Message: "Test activity not found",
			}
		}

		//check attempts
		_, errVal, err := app.CourseItemSrv.GetAttemptsLeft(tx, term.CourseID, reqData.CourseItemID, userData.ID, term)
		if err != nil {
			return err
		}
		if errVal != nil {
			return errVal
		}

		isAnotherNotRunning, err := app.ActivitySrv.CheckAnotherInstanceNotRunning(tx, courseItem.ID, userData.ID)
		if err != nil {
			return err
		}
		if !isAnotherNotRunning {
			return &common.ErrorResponse{
				Code:    409,
				Message: "Another instance of this test is already prepared or active",
			}
		}

		// Create instance
		activityInstance = &models.ActivityInstance{
			ParticipantID: userData.ID,
			TermID:        term.ID,
			CourseItemID:  courseItem.ID,
		}

		// Add result object
		activityInstance.Result = &models.CourseItemResult{
			Version:      0,
			CourseItemID: activityInstance.CourseItemID,
			TermID:       activityInstance.TermID,
			StudentID:    activityInstance.ParticipantID,
			TargetTime:   time.Now(),
		}

		if err := tx.Save(&activityInstance).Error; err != nil {
			return &common.ErrorResponse{
				Code:    500,
				Message: "Failed to create test instance",
				Details: err.Error(),
			}
		}

		return nil
	}); err != nil {
		return err
	}

	c.JSON(200, ActivityInstancePrepareResponse{
		InstanceID: activityInstance.ID,
	})

	return nil
}
