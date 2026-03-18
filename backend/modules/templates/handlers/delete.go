package handlers

import (
	"elogika.vsb.cz/backend/auth"
	"elogika.vsb.cz/backend/initializers"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/repositories"
	"elogika.vsb.cz/backend/services"
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// @Description Newly created template
type TemplateDeleteResponse struct {
	Success bool `json:"success"`
}

// @Summary Get template by id
// @Tags Templates
// @Security ApiKeyAuth
// @Produce  json
// @Param courseId path int true "ID of the corresponding course"
// @Param templateId path int true "ID of the requested template"
// @Success 200 {object} TemplateDeleteResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/courses/{courseId}/templates/{templateId} [delete]
func TemplateDelete(c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, params, _ := utils.GetRequestData[
		struct {
			CourseID   uint `uri:"courseId" binding:"required"`
			TemplateID uint `uri:"templateId" binding:"required"`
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

	termSrv := services.NewTemplateService(repositories.NewTemplateRepository())

	err = utils.Transaction(initializers.DB, func(tx *gorm.DB) error {
		templateService := services.TemplateService{}
		template, err := templateService.GetTemplateByID(tx, params.CourseID, params.TemplateID, userData.ID, userRole, nil, true, nil)
		if err != nil {
			return err
		}

		err = termSrv.CheckNotUsed(tx, template.ID)
		if err != nil {
			return err
		}

		if err := tx.
			Delete(&template).Error; err != nil {
			return &common.ErrorResponse{
				Code:    403,
				Message: "Failed to delete template",
			}
		}

		return nil
	})
	if err != nil {
		return err
	}

	c.JSON(200, TemplateDeleteResponse{
		Success: true,
	})
	return nil
}
