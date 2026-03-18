package handlers

import (
	"time"

	"elogika.vsb.cz/backend/auth"
	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/repositories"
	"elogika.vsb.cz/backend/services"
	services_course_item "elogika.vsb.cz/backend/services/courseItem"
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type TestInstancePrepareRequest struct {
	TermID       uint `json:"termId" uri:"termId" binding:"required"`             // TODO check that user has permission for this term
	CourseItemID uint `json:"courseItemId" uri:"courseItemId" binding:"required"` // TODO check that user has permission for this term
}

type TestInstancePrepareResponse struct {
	InstanceID uint `json:"instanceId"`
}

// @Summary Starts activity instance for user
// @Tags Activities
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param courseId path int true "ID of the corresponding course"
// @Param body body TestGeneratorRequest true "Ability to filter results"
// @Success 200 {object} TestInstancePrepareResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/courses/{courseId}/activities/start [get]
func ActivityInstancePrepare(c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, params, reqData := utils.GetRequestData[
		struct {
			CourseID uint `uri:"courseId" binding:"required"`
		},
		TestInstancePrepareRequest,
	](c)
	if err != nil {
		return err
	}

	// TODO validate from here

	// Check role validity
	if err := auth.GetClaimCourseRole(userData, params.CourseID, userRole); err != nil {
		return err
	}
	if userRole != enums.CourseUserRoleStudent {
		return &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
		}
	}

	courseItemSrv := services_course_item.NewCourseItemService(repositories.NewCourseItemRepository())
	activitySrv := services.NewActivityService(repositories.NewActivityRepository())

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

		itemTree, err := courseItemSrv.LoadTree(tx, params.CourseID, term.CourseItemID, userData.ID, userRole, nil, nil)
		if err != nil {
			return err
		}

		courseItem := courseItemSrv.FindInTree(itemTree, reqData.CourseItemID)
		if courseItem == nil {
			return &common.ErrorResponse{
				Code:    404,
				Message: "Test activity not found",
			}
		}

		//check attempts
		_, errVal, err := courseItemSrv.GetAttemptsLeft(tx, term.CourseID, term.CourseItemID, userData.ID, term)
		if err != nil {
			return err
		}
		if errVal != nil {
			return errVal
		}

		isAnotherNotRunning, err := activitySrv.CheckAnotherInstanceNotRunning(tx, courseItem.ID, userData.ID)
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

	c.JSON(200, TestInstancePrepareResponse{
		InstanceID: activityInstance.ID,
	})

	return nil
}
