package handlers

import (
	"elogika.vsb.cz/backend/auth"
	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/modules/templates/dtos"
	"elogika.vsb.cz/backend/modules/tests/helpers"
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
)

// @Description Request to insert new template
type TemplatePreviewRequest struct {
	Title         string                  `json:"title" binding:"required"`
	Description   string                  `json:"description"`
	MixBlocks     bool                    `json:"mixBlocks"`
	MixEverything bool                    `json:"mixEverything"`
	Blocks        []dtos.TemplateBlockDTO `json:"blocks" binding:"required"`
}

// @Description Newly created template
type TemplatePreviewResponse struct {
	Blocks []helpers.GeneratorCacheBlock `json:"blocks"`
}

// @Summary Preview a template
// @Tags Templates
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param courseId path int true "ID of the corresponding course"
// @Param body body TemplatePreviewRequest true "New data for template"
// @Success 200 {object} TemplatePreviewResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 422 {object} common.ErrorResponse "Data validation errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/courses/{courseId}/templates [post]
func Preview(c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, params, reqData := utils.GetRequestData[
		struct {
			CourseID uint `uri:"courseId" binding:"required"`
		},
		TemplateInsertRequest,
	](c)
	if err != nil {
		return err
	}

	// TODO validate from here

	// Check role validity
	if err := auth.GetClaimCourseRole(userData, params.CourseID, userRole); err != nil {
		return err
	}
	// If not admin, garant, or tutor
	if userRole != enums.CourseUserRoleGarant && userRole != enums.CourseUserRoleTutor {
		return &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
		}
	}

	template := &models.Template{
		ID:          0,
		CreatedByID: userData.ID,
		ManagedBy:   userRole,
		CourseID:    params.CourseID,
		Version:     1,
	}

	for _, block := range reqData.Blocks {
		b := &models.TemplateBlock{
			DifficultyFrom:     block.DifficultyFrom,
			DifficultyTo:       block.DifficultyTo,
			QuestionFormat:     block.QuestionFormat,
			QuestionCount:      block.QuestionCount,
			AnswerCount:        block.AnswerCount,
			AnswerDistribution: block.AnswerDistribution,
			AllowEmptyAnswers:  block.AllowEmptyAnswers,
		}

		for _, segment := range block.Segments {
			s := &models.TemplateBlockSegment{
				ChapterID:     segment.ChapterID,
				CategoryID:    segment.CategoryID,
				QuestionCount: segment.QuestionCount,
				StepsMode:     segment.StepsMode,
				FilterBy:      segment.FilterBy,
			}

			if err := initializers.DB.Where("category_id = ? and id in ?", segment.CategoryID, segment.Steps).Find(&s.Steps).Error; err != nil {
				return &common.ErrorResponse{
					Code:    500,
					Message: "Failed to load preview steps",
					Details: err.Error(),
				}
			}

			if err := initializers.DB.Where("id in ?", segment.Questions).Find(&s.Questions).Error; err != nil {
				return &common.ErrorResponse{
					Code:    500,
					Message: "Failed to load preview questions",
					Details: err.Error(),
				}
			}

			b.Segments = append(b.Segments, s)
		}

		template.Blocks = append(template.Blocks, b)
	}

	generatorCache, err := helpers.LoadQuestionsByTemplate(template, &models.CourseItem{
		CreatedById: userData.ID,
		ManagedBy:   userRole,
		TestDetail: &models.CourseItemTest{
			TestType: enums.QuestionTypeExam,
		},
	})
	if err != nil {
		return err
	}

	c.JSON(200, TemplatePreviewResponse{
		Blocks: generatorCache.Blocks,
	})

	return nil
}
