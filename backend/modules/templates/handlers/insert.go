package handlers

import (
	"elogika.vsb.cz/backend/auth"
	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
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

// @Description Request to insert new template
type TemplateInsertRequest struct {
	Title         string                  `json:"title" binding:"required"`
	Description   string                  `json:"description"`
	MixBlocks     bool                    `json:"mixBlocks"`
	MixEverything bool                    `json:"mixEverything"`
	Blocks        []dtos.TemplateBlockDTO `json:"blocks" binding:"required"`
}

// @Description Newly created template
type TemplateInsertResponse struct {
	Data dtos.TemplateDTO `json:"data"`
}

// @Summary Create new template
// @Tags Templates
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param courseId path int true "ID of the corresponding course"
// @Param body body TemplateInsertRequest true "New data for template"
// @Success 200 {object} TemplateInsertResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 422 {object} common.ErrorResponse "Data validation errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/courses/{courseId}/templates [post]
func Insert(c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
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

	templateSrv := services.NewTemplateService(repositories.NewTemplateRepository())

	if err := templateSrv.CheckBlockWeightsAndCount(reqData.Blocks); err != nil {
		return err
	}

	template := &models.Template{
		ID:            0,
		Title:         reqData.Title,
		Description:   reqData.Description,
		MixBlocks:     reqData.MixBlocks,
		MixEverything: reqData.MixEverything,
		CreatedByID:   userData.ID,
		ManagedBy:     userRole,
		CourseID:      params.CourseID,
		Version:       1,
	}

	if err = utils.Transaction(initializers.DB, func(tx *gorm.DB) error {
		if err := tx.Save(&template).Error; err != nil {
			return &common.ErrorResponse{
				Code:    500,
				Message: "Failed to insert template",
			}
		}

		if err := templateSrv.UpdateBlocks(tx, template, reqData.Blocks); err != nil {
			return err
		}
		return nil
	}); err != nil {
		return err
	}

	templateServ := services.NewTemplateService(repositories.NewTemplateRepository())
	template, err = templateServ.GetTemplateByID(initializers.DB, params.CourseID, template.ID, userData.ID, userRole, nil, true, nil)
	if err != nil {
		return err
	}

	c.JSON(200, TemplateInsertResponse{
		Data: dtos.TemplateDTO{}.From(template),
	})
	return nil
}
