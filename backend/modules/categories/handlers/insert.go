package handlers

import (
	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/categories/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// @Description Request to insert new category
type CategoryInsertRequest struct {
	Name      string         `json:"name" binding:"required" validate:"min=1,max=100"` // Name of the category
	Steps     []dtos.StepDTO `json:"steps"`                                            // All steps for this category
	ChapterID uint           `json:"chapterId" binding:"required"`                     // Chapter data
}

// @Description Newly created category
type CategoryInsertResponse struct {
	Data dtos.CategoryDTO `json:"data"`
}

// @Summary Create new category
// @Tags Categories
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param courseId path int true "ID of the corresponding course"
// @Param body body CategoryInsertRequest true "New data for category"
// @Success 200 {object} CategoryInsertResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 422 {object} common.ErrorResponse "Data validation errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/courses/{courseId}/categories [post]
func Insert(app *app.App, c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, params, reqData := utils.GetRequestData[
		struct {
			CourseID uint `uri:"courseId" binding:"required"`
		},
		CategoryInsertRequest,
	](c)
	if err != nil {
		return err
	}

	// TODO validate from here

	// If not admin or garant
	if userRole != enums.CourseUserRoleAdmin && userRole != enums.CourseUserRoleGarant {
		return &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
			Details: "Code: 15",
		}
	}

	category := &models.Category{
		ID:        0,
		Version:   1,
		CourseID:  params.CourseID,
		Name:      reqData.Name,
		ChapterID: reqData.ChapterID,
	}

	err = utils.Transaction(initializers.DB, func(tx *gorm.DB) error {
		if err := tx.Save(&category).Error; err != nil {
			return &common.ErrorResponse{
				Code:    500,
				Message: "Failed to update category",
			}
		}

		// sync steps
		_, err := app.CategorySrv.SyncSteps(tx, category, reqData.Steps)
		if err != nil {
			return &common.ErrorResponse{
				Code:    500,
				Message: "Failed to create steps",
			}
		}

		return nil
	})
	if err != nil {
		return err
	}

	category, err = app.CategoryRepo.GetCategoryByID(initializers.DB, params.CourseID, category.ID, nil)
	if err != nil {
		return err
	}

	c.JSON(200, CategoryInsertResponse{
		Data: dtos.CategoryDTO{}.From(category),
	})
	return nil
}
