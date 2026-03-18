package handlers

import (
	"elogika.vsb.cz/backend/auth"
	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/modules/questions/dtos"
	"elogika.vsb.cz/backend/repositories"
	"elogika.vsb.cz/backend/services"
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type QuestionCheckResponse struct {
	CheckedBy []dtos.QuestionCheckedByDTO `json:"checkedBy"`
}

// @Summary Marks that question correctness has been checked by invocating user
// @Tags Questions
// @Security ApiKeyAuth
// @Produce  json
// @Param courseId path int true "ID of the corresponding course"
// @Param questionId path int true "ID of the checked question"
// @Success 200 {object} QuestionCheckResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/courses/{courseId}/questions/{questionId}/check [post]
func Check(c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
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

	// Check role validity
	if err := auth.GetClaimCourseRole(userData, params.CourseID, userRole); err != nil {
		return err
	}

	questionSrv := services.NewQuestionService(repositories.NewQuestionRepository())

	err = utils.Transaction(initializers.DB, func(tx *gorm.DB) error {
		question, err := questionSrv.GetQuestionByID(tx, params.CourseID, params.QuestionID, userData.ID, userRole, nil, false, nil)
		if err != nil {
			return err
		}

		questionCheckModel := models.QuestionCheck{
			QuestionID: question.ID,
			UserID:     userData.ID,
		}

		if err := tx.Model(&models.QuestionCheck{}).Create(&questionCheckModel).Error; err != nil {
			return &common.ErrorResponse{
				Code:    500,
				Message: "Failed to check question",
			}
		}

		return nil
	})
	if err != nil {
		return err
	}

	questionChecks, err := questionSrv.GetQuestionChecks(initializers.DB, params.QuestionID)
	if err != nil {
		return err
	}

	checkedBy := make([]dtos.QuestionCheckedByDTO, len(questionChecks))
	for i, userCheck := range questionChecks {
		checkedBy[i] = dtos.QuestionCheckedByDTO{}.From(userCheck)
	}

	c.JSON(200, QuestionCheckResponse{
		CheckedBy: checkedBy,
	})
	return nil
}
