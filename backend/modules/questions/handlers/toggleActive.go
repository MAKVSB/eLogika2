package handlers

import (
	"time"

	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/initializers"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// @Description Newly created question
type QuestionToggleActiveResponse struct {
	Active bool `json:"active"`
}

type CourseToggleActiveUri struct {
	CourseID   uint `uri:"courseId" binding:"required"`
	QuestionID uint `uri:"questionId" binding:"required"`
}

// @Summary Activate/Deactivate question
// @Tags Questions
// @Security ApiKeyAuth
// @Produce  json
// @Param courseId path int true "ID of the corresponding course"
// @Param questionId path int true "ID of the updated question"
// @Success 200 {object} QuestionToggleActiveResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 422 {object} common.ErrorResponse "Data validation errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/courses/{courseId}/questions/{questionId}/toggleActive [patch]
func QuestionToggleActive(app *app.App, c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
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

	err = utils.Transaction(initializers.DB, func(tx *gorm.DB) error {
		question, err := app.QuestionSrv.GetQuestionByID(tx, params.CourseID, params.QuestionID, userData.ID, userRole, nil, false, nil, false, false)
		if err != nil {
			return err
		}

		// Update only selected values
		question.Active = !question.Active
		question.UpdatedByID = userData.ID
		question.UpdatedAt = time.Now()

		if err := tx.Save(&question).Error; err != nil {
			return &common.ErrorResponse{
				Code:    500,
				Message: "Failed to update question",
			}
		}

		return nil
	})
	if err != nil {
		return err
	}

	question, err := app.QuestionSrv.GetQuestionByID(initializers.DB, params.CourseID, params.QuestionID, userData.ID, userRole, nil, false, nil, false, false)
	if err != nil {
		return err
	}

	c.JSON(200, QuestionToggleActiveResponse{
		Active: question.Active,
	})
	return nil
}
