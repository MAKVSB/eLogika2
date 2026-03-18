package handlers

import (
	"elogika.vsb.cz/backend/auth"
	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/repositories"
	services_autobonus "elogika.vsb.cz/backend/services/autobonus"
	services_course_item "elogika.vsb.cz/backend/services/courseItem"
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// @Description Newly created courseItem
type CourseItemSelectResultResponse struct {
	Success bool `json:"success"`
}

// @Summary Get courseItem by id
// @Tags CourseItems
// @Security ApiKeyAuth
// @Produce  json
// @Param courseId path int true "ID of the corresponding course"
// @Param courseItemId path int true "ID of the requested item"
// @Success 200 {object} CourseItemListResultsResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/courses/{courseId}/items/{courseItemId}/results/{resultId} [put]
func SelectResult(c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, params, _ := utils.GetRequestData[
		struct {
			CourseID     uint `uri:"courseId" binding:"required"`
			CourseItemID uint `uri:"courseItemId" binding:"required"`
			ResultID     uint `uri:"resultId" binding:"required"`
		},
		any,
	](c)
	if err != nil {
		return err
	}

	// TODO validate from here

	// Check role validity
	if err := auth.GetClaimCourseRole(userData, params.CourseID, userRole); err != nil {
		return err
	}

	courseItemService := services_course_item.NewCourseItemService(repositories.NewCourseItemRepository())
	autobonusService := services_autobonus.NewAutobonusService(repositories.NewAutobonusRepository())

	// Check if user can manage course item
	courseItem, err := courseItemService.GetCourseItemByID(initializers.DB, params.CourseID, params.CourseItemID, userData.ID, userRole, nil, true, nil)
	if err != nil {
		return err
	}

	if !courseItem.IsManagable {
		return &common.ErrorResponse{
			Code:    401,
			Message: "Not enough permissions",
		}
	}

	if err := utils.Transaction(initializers.DB, func(tx *gorm.DB) error {

		var thisResult *models.CourseItemResult
		if err := tx.
			Where("course_item_id = ?", courseItem.ID).
			First(&thisResult, params.ResultID).Error; err != nil {
			return &common.ErrorResponse{
				Code:    500,
				Message: "Failed to find result",
				Details: err.Error(),
			}
		}

		if thisResult.Selected {
			// Results that is tried to be selected is already selected => unselect it
			thisResult.Selected = false
			if err := tx.
				Save(&thisResult).Error; err != nil {
				return &common.ErrorResponse{
					Code:    500,
					Message: "Failed to unselect result",
					Details: err.Error(),
				}
			}
		} else {
			// Result is trying to be newly selected => unselect all, select this
			if err := tx.
				Model(&models.CourseItemResult{}).
				Where("course_item_id = ?", params.CourseItemID).
				Where("student_id = ?", thisResult.StudentID).
				Update("selected", false).Error; err != nil {
				return &common.ErrorResponse{
					Code:    500,
					Message: "Failed to unselect all other results",
					Details: err.Error(),
				}
			}

			thisResult.Selected = true
			if err := tx.
				Save(&thisResult).Error; err != nil {
				return &common.ErrorResponse{
					Code:    500,
					Message: "Failed to select result",
					Details: err.Error(),
				}
			}
		}

		err = autobonusService.SplitBonusPointsAllStudents(tx, params.CourseID)
		if err != nil {
			return err
		}

		return nil
	}); err != nil {
		return err
	}

	c.JSON(200, CourseItemSelectResultResponse{
		Success: true,
	})

	return nil
}
