package handlers

import (
	"elogika.vsb.cz/backend/auth"
	"elogika.vsb.cz/backend/initializers"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/modules/templates/dtos"
	"elogika.vsb.cz/backend/repositories"
	"elogika.vsb.cz/backend/services"
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// @Description Request to update template
type TemplateUpdateRequest struct {
	Version       uint                    `json:"version" binding:"required"`
	Title         string                  `json:"title" binding:"required"`
	Description   string                  `json:"description"`
	MixBlocks     bool                    `json:"mixBlocks"`
	MixEverything bool                    `json:"mixEverything"`
	Blocks        []dtos.TemplateBlockDTO `json:"blocks" binding:"required"`
}

// @Description Newly created template
type TemplateUpdateResponse struct {
	Data dtos.TemplateDTO `json:"data"`
}

// @Summary Create new template
// @Tags Categories
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param courseId path int true "ID of the corresponding course"
// @Param body body TemplateUpdateRequest true "New data for template"
// @Success 200 {object} TemplateUpdateResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 422 {object} common.ErrorResponse "Data validation errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/courses/{courseId}/templates [put]
func Update(c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, params, reqData := utils.GetRequestData[
		struct {
			CourseID   uint `uri:"courseId" binding:"required"`
			TemplateID uint `uri:"templateId" binding:"required"`
		},
		TemplateUpdateRequest,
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

	templateSrv := services.NewTemplateService(repositories.NewTemplateRepository())

	if err := templateSrv.CheckBlockWeightsAndCount(reqData.Blocks); err != nil {
		return err
	}

	if err = utils.Transaction(initializers.DB, func(tx *gorm.DB) error {
		template, err := templateSrv.GetTemplateByID(tx, params.CourseID, params.TemplateID, userData.ID, userRole, nil, true, &reqData.Version)
		if err != nil {
			return err
		}

		template.Version = template.Version + 1
		template.Title = reqData.Title
		template.Description = reqData.Description
		template.MixBlocks = reqData.MixBlocks
		template.MixEverything = reqData.MixEverything

		if err := templateSrv.UpdateBlocks(tx, template, reqData.Blocks); err != nil {
			return err
		}

		if err := tx.Save(&template).Error; err != nil {
			return &common.ErrorResponse{
				Code:    500,
				Message: "Failed to update template",
			}
		}

		return nil
	}); err != nil {
		return err
	}

	template, err := templateSrv.GetTemplateByID(initializers.DB, params.CourseID, params.TemplateID, userData.ID, userRole, nil, true, nil)
	if err != nil {
		return err
	}

	c.JSON(200, TemplateUpdateResponse{
		Data: dtos.TemplateDTO{}.From(template),
	})

	return nil
}
