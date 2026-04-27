package handlers

import (
	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/initializers"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/modules/questions/dtos"
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type QuestionListResponse struct {
	Items      []dtos.QuestionListItemDTO `json:"items"`
	ItemsCount int64                      `json:"itemsCount"`
}

type QuestionListRequest struct {
	common.SearchRequest
}

// @Summary List all available questions in course
// @Tags Questions
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param courseId path int true "ID of the corresponding course"
// @Param body body QuestionListRequest true "Ability to filter results"
// @Success 200 {object} QuestionListResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/courses/{courseId}/questions [get]
func List(app *app.App, c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, params, _, searchParams := utils.GetRequestDataWithSearch[
		struct {
			CourseID uint `uri:"courseId" binding:"required"`
		},
		any,
	](c, "search")
	if err != nil {
		return err
	}

	// TODO validate from here 2
	modifier := func(db *gorm.DB) *gorm.DB {
		return db.
			Preload("CourseLink.Chapter").
			Preload("CourseLink.Category")
	}
	questions, questionCount, err := app.QuestionSrv.ListQuestions(initializers.DB, params.CourseID, userData.ID, userRole, &modifier, false, searchParams)
	if err != nil {
		return err
	}

	// Convert to DTOs
	dtoList := make([]dtos.QuestionListItemDTO, len(questions))
	for i, q := range questions {
		dtoList[i] = dtos.QuestionListItemDTO{}.From(q)
	}

	c.JSON(200, QuestionListResponse{
		Items:      dtoList,
		ItemsCount: questionCount,
	})
	return nil
}
