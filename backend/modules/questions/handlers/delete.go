package handlers

import (
	"elogika.vsb.cz/backend/auth"
	"elogika.vsb.cz/backend/initializers"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/services"
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// @Description Newly created question
type QuestionDeleteResponse struct {
	Success bool `json:"success"`
}

// @Summary Modify question
// @Tags Questions
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param courseId path int true "ID of the corresponding course"
// @Param questionId path int true "ID of the updated question"
// @Param body body QuestionUpdateRequest true "New data for question"
// @Success 200 {object} QuestionUpdateResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 422 {object} common.ErrorResponse "Data validation errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/courses/{courseId}/questions/{questionId} [delete]
func QuestionDelete(c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, params, _ := utils.GetRequestData[
		struct {
			CourseID   uint `uri:"courseId" binding:"required"`
			QuestionID uint `uri:"questionId" binding:"required"`
		},
		any,
	](c)
	if err != nil {
		return err
	}

	// TODO validate from here

	questionService := services.QuestionService{}
	// Check role validity
	if err := auth.GetClaimCourseRole(userData, params.CourseID, userRole); err != nil {
		return err
	}

	err = utils.Transaction(initializers.DB, func(tx *gorm.DB) error {
		// Get question
		question, err := questionService.GetQuestionByID(tx, params.CourseID, params.QuestionID, userData.ID, userRole, nil, true, nil)
		if err != nil {
			return err
		}

		question.UpdatedByID = userData.ID

		if err := tx.Save(&question).Error; err != nil {
			return &common.ErrorResponse{
				Code:    500,
				Message: "Failed to insert question",
			}
		}

		// Unlink question from course
		if err := tx.
			Delete(&question.CourseLink).Error; err != nil {
			return &common.ErrorResponse{
				Code:    500,
				Message: "Failed to unlink question from course",
				Details: err.Error(),
			}
		}

		return nil
	})
	if err != nil {
		return err
	}

	c.JSON(200, QuestionDeleteResponse{
		Success: true,
	})
	return nil
}
