package handlers

import (
	"elogika.vsb.cz/backend/auth"
	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/repositories"
	services_course_item "elogika.vsb.cz/backend/services/courseItem"
	services_test "elogika.vsb.cz/backend/services/test"
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
)

type TestEvaluationRequest struct {
	CourseItemID uint  `json:"courseItemId" binding:"required"`
	TermID       *uint `json:"termId"`
	TestID       *uint `json:"testId"`
	InstanceID   *uint `json:"instanceId"`
}

type TestEvaluationResponse struct {
	Success bool `json:"success"`
}

// @Summary (Re)evaluates test
// @Tags Tests
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param courseId path int true "ID of the corresponding course"
// @Param instanceId path int true "ID of the corresponding test instance"
// @Param body body TestEvaluationRequest true "Ability to filter results"
// @Success 200 {object} EvaluateResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/courses/{courseId}/tests/evaluate [POST]

func TestEvaluate(c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, params, reqData := utils.GetRequestData[
		struct {
			CourseID uint `uri:"courseId" binding:"required"`
		},
		TestEvaluationRequest,
	](c)
	if err != nil {
		return err
	}

	// TODO validate from here

	// Check role validity
	if err := auth.GetClaimCourseRole(userData, params.CourseID, userRole); err != nil {
		return err
	}

	// Check if tutor/garant can view/modify courseItem
	courseItemService := services_course_item.NewCourseItemService(repositories.NewCourseItemRepository())
	courseItem, err := courseItemService.GetCourseItemByID(initializers.DB, params.CourseID, reqData.CourseItemID, userData.ID, userRole, nil, true, nil)
	if err != nil {
		return err
	}

	transaction := initializers.DB.Begin()

	testService := services_test.NewTestService(repositories.NewTestRepository())

	if reqData.InstanceID != nil {
		err = testService.EvaluateInstance(transaction, *reqData.InstanceID, &userData.ID, true)
		if err != nil {
			return err
		}

		var instanceData models.TestInstance
		if err := transaction.Find(&instanceData, reqData.InstanceID).Error; err != nil {
			return &common.ErrorResponse{
				Code:    500,
				Message: "Failed to load instance data",
				Details: err.Error(),
			}
		}

		err = courseItemService.RepickAllResults(transaction, params.CourseID, instanceData.ParticipantID)
		if err != nil {
			transaction.Rollback()
			return err
		}
	} else {
		var instanceIDs []uint
		query := transaction.
			Model(models.TestInstance{}).
			Where("course_item_id = ?", courseItem.ID)

		if reqData.TermID != nil {
			query = query.Where("term_id = ?", reqData.TermID)
		}

		if reqData.TestID != nil {
			query = query.Where("test_id = ?", reqData.TestID)
		}

		if err := query.Pluck("id", &instanceIDs).Error; err != nil {
			return &common.ErrorResponse{
				Code:    500,
				Message: "Failed to fetch test",
				Details: err.Error(),
			}
		}

		for _, instanceID := range instanceIDs {
			var instanceData models.TestInstance
			if err := transaction.Find(&instanceData, instanceID).Error; err != nil {
				return &common.ErrorResponse{
					Code:    500,
					Message: "Failed to load instance data",
					Details: err.Error(),
				}
			}
			err = testService.EvaluateInstance(transaction, instanceID, &userData.ID, true)
			if err != nil {
				return err
			}

			err = courseItemService.RepickAllResults(transaction, params.CourseID, instanceData.ParticipantID)
			if err != nil {
				transaction.Rollback()
				return err
			}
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

	c.JSON(200, TestEvaluationResponse{
		Success: true,
	})

	return nil
}
