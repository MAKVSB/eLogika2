package handlers

import (
	"time"

	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/modules/questions/dtos"
	"elogika.vsb.cz/backend/utils"
	"elogika.vsb.cz/backend/utils/tiptap"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// @Description Request to insert new question
type QuestionInsertRequest struct {
	Title              string                        `json:"title" binding:"required" validate:"min=1,max=100" example:"Is number even ?"` // Title of the question (for listing only)
	Content            *models.TipTapContent         `json:"content" binding:"required" ts_type:"JSONContent"`                             // Question text in json (Using TipTap editor format)
	TimeToRead         int                           `json:"timeToRead"`                                                                   // Estimated time in seconds it takes a user to read the question.
	TimeToProcess      int                           `json:"timeToProcess"`                                                                // Estimated time in seconds it takes to think about solution and evaluate common parts of solution (drawing graphs and other)
	QuestionType       enums.QuestionTypeEnum        `json:"questionType" binding:"required" validate:"required"`                          // Type of the question
	QuestionFormat     enums.QuestionFormatEnum      `json:"questionFormat" binding:"required" validate:"required"`                        // Format of the question
	IncludeAnswerSpace bool                          `json:"includeAnswerSpace"`                                                           // Defines if a box of empty space should be included after open question
	Active             bool                          `json:"active"`                                                                       // Is the question in active pool for selection
	Answers            []dtos.QuestionAnswerAdminDTO `json:"answers"`                                                                      // All answers for this question
	ChapterID          uint                          `json:"chapterId" binding:"required" validate:"required"`                             // ID of the chapter
	CategoryID         *uint                         `json:"categoryId" validate:"optional" ts_type:"number | null"`                       // ID of the category
	Steps              []uint                        `json:"steps"`                                                                        // Steps required for answering question
}

// @Description Newly created question
type QuestionInsertResponse struct {
	Data dtos.QuestionAdminDTO `json:"data"`
}

// @Summary Create new question
// @Tags Questions
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param courseId path int true "ID of the corresponding course"
// @Param body body QuestionInsertRequest true "New data for question"
// @Success 200 {object} QuestionInsertResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 422 {object} common.ErrorResponse "Data validation errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/courses/{courseId}/questions [post]
func QuestionInsert(app *app.App, c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, params, reqData := utils.GetRequestData[
		struct {
			CourseID uint `uri:"courseId" binding:"required"`
		},
		QuestionInsertRequest,
	](c)
	if err != nil {
		return err
	}

	// TODO validate from here

	// If not admin, garant, or tutor
	if userRole != enums.CourseUserRoleGarant && userRole != enums.CourseUserRoleTutor {
		return &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
			Details: "Code: 65",
		}
	}

	var newQuestionId uint
	err = utils.Transaction(initializers.DB, func(tx *gorm.DB) error {
		//Create question
		question := &models.Question{
			ID:                 0,
			Version:            1,
			Title:              reqData.Title,
			Content:            reqData.Content,
			TimeToRead:         reqData.TimeToRead,
			TimeToProcess:      reqData.TimeToProcess,
			QuestionType:       reqData.QuestionType,
			QuestionFormat:     reqData.QuestionFormat,
			IncludeAnswerSpace: reqData.IncludeAnswerSpace,
			CreatedAt:          time.Now(),
			CreatedByID:        userData.ID,
			UpdatedAt:          time.Now(),
			UpdatedByID:        userData.ID,
			ManagedBy:          userRole,
			Active:             reqData.Active,
			AnswerCount:        uint(len(reqData.Answers)),
			QuestionGroup: &models.QuestionGroup{
				OriginalName: reqData.Title,
			},
			CourseLink: &models.CourseQuestion{
				Version:    1,
				CourseID:   params.CourseID,
				ChapterID:  reqData.ChapterID,
				CategoryID: reqData.CategoryID,
			},
		}

		err = tiptap.FindAndSaveRelations(tx, userData.ID, reqData.Content, &question, "ContentFiles")
		if err != nil {
			return err
		}

		if err := tx.Save(&question).Error; err != nil {
			return &common.ErrorResponse{
				Code:    500,
				Message: "Failed to insert question",
			}
		}

		// Sync steps
		question, err = app.QuestionRepo.SyncSteps(tx, question, reqData.CategoryID, reqData.Steps)
		if err != nil {
			return err
		}

		// sync answers
		err = app.QuestionSrv.SyncAnswers(tx, userData.ID, question, reqData.Answers, true)
		if err != nil {
			return err
		}

		newQuestionId = question.ID
		return nil
	})
	if err != nil {
		return err
	}

	question, err := app.QuestionSrv.GetQuestionByID(initializers.DB, params.CourseID, newQuestionId, userData.ID, userRole, nil, true, nil, false, false)
	if err != nil {
		return err
	}

	allFiles := question.ContentFiles
	for _, answer := range question.Answers {
		allFiles = append(allFiles, answer.Answer.ContentFiles...)
	}

	filesToken, err := utils.GetFilesToken(c, userData.ID, allFiles)
	if err != nil {
		return err
	}

	c.JSON(200, QuestionInsertResponse{
		Data: dtos.QuestionAdminDTO{}.From(question, filesToken),
	})
	return nil
}
