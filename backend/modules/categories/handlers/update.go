package handlers

import (
	"elogika.vsb.cz/backend/auth"
	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/categories/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/repositories"
	"elogika.vsb.cz/backend/services"
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// @Description Request to update category
type CategoryUpdateRequest struct {
	Name      string         `json:"name" binding:"required"`    // Name of the category
	Steps     []dtos.StepDTO `json:"steps"`                      // Steps
	ChapterID uint           `json:"chapterId"`                  // Chapter data
	Version   uint           `json:"version" binding:"required"` // Version signature to prevent concurrency problems
}

// @Description Newly created category
type CategoryUpdateResponse struct {
	Data dtos.CategoryDTO `json:"data"`
}

// @Summary Modify category
// @Tags Categories
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param courseId path int true "ID of the corresponding course"
// @Param categoryId path int true "ID of the updated category"
// @Param body body CategoryUpdateRequest true "New data for category"
// @Success 200 {object} CategoryUpdateResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 422 {object} common.ErrorResponse "Data validation errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/courses/{courseId}/categories/{categoryId} [put]
func Update(c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, params, reqData := utils.GetRequestData[
		struct {
			CourseID   uint `uri:"courseId" binding:"required"`
			CategoryID uint `uri:"categoryId" binding:"required"`
		},
		CategoryUpdateRequest,
	](c)
	if err != nil {
		return err
	}

	// TODO validate from here

	// Check role validity
	if err := auth.GetClaimCourseRole(userData, params.CourseID, userRole); err != nil {
		return err
	}
	// If not admin or garant
	if userRole != enums.CourseUserRoleAdmin && userRole != enums.CourseUserRoleGarant {
		return &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
		}
	}

	categoryRepo := repositories.CategoryRepository{}
	categorySrv := services.NewCategoryService(repositories.NewCategoryRepository())
	category, err := categoryRepo.GetCategoryByID(initializers.DB, params.CourseID, params.CategoryID, &reqData.Version)
	if err != nil {
		return err
	}

	err = utils.Transaction(initializers.DB, func(tx *gorm.DB) error {
		// Update only selected values
		category.Version = reqData.Version + 1
		category.Name = reqData.Name
		if category.ChapterID != reqData.ChapterID {
			category.ChapterID = reqData.ChapterID
			// Update all connected questions
			if err := tx.
				Model(models.Question{}).
				Where("category_id = ?", category.ID).
				Update("chapter_id", reqData.ChapterID).Error; err != nil {
				return &common.ErrorResponse{
					Code:    500,
					Message: "Failed to update connected questions",
				}
			}
		}

		if err := tx.Save(&category).Error; err != nil {
			return &common.ErrorResponse{
				Code:    500,
				Message: "Failed to update category",
			}
		}

		// sync steps
		categorySrv.SyncSteps(tx, category, reqData.Steps)

		// TODO recalculate question difficulty
		return nil
	})
	if err != nil {
		return err
	}

	category, err = categoryRepo.GetCategoryByID(initializers.DB, params.CourseID, params.CategoryID, nil)
	if err != nil {
		return err
	}

	c.JSON(200, CategoryUpdateResponse{
		Data: dtos.CategoryDTO{}.From(category),
	})

	return nil
}
