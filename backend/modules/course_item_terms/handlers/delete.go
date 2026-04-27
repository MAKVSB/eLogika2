package handlers

import (
	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/initializers"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// @Description Get Term by id
type TermsDeleteResponse struct {
	Success bool `json:"success"`
}

// @Summary Delete term
// @Tags Terms
// @Security ApiKeyAuth
// @Produce  json
// @Param courseId path int true "ID of the corresponding course"
// @Param courseItemId path int true "ID of the corresponding course item"
// @Param termId path int true "ID of the requested item"
// @Success 200 {object} TermsGetByIdResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/courses/{courseId}/items/{courseItemId}/terms/{termId} [delete]
func Delete(app *app.App, c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, params, _ := utils.GetRequestData[
		struct {
			CourseID     uint `uri:"courseId" binding:"required"`
			CourseItemID uint `uri:"courseItemId" binding:"required"`
			TermID       uint `uri:"termId" binding:"required"`
		},
		any,
	](c)
	if err != nil {
		return err
	}

	// TODO validate from here

	err = utils.Transaction(initializers.DB, func(tx *gorm.DB) error {
		term, err := app.TermSrv.GetTermByID(tx, params.CourseID, params.CourseItemID, params.TermID, userData.ID, userRole, nil, false, nil)
		if err != nil {
			return err
		}

		err = app.TermSrv.CheckWithoutStudents(tx, params.TermID)
		if err != nil {
			return err
		}

		err = app.TermSrv.CheckNoInstance(tx, params.TermID)
		if err != nil {
			return err
		}

		if err := tx.Delete(&term).Error; err != nil {
			return &common.ErrorResponse{
				Code:    500,
				Message: "Failed to delete term",
				Details: err.Error(),
			}
		}

		return nil
	})
	if err != nil {
		return err
	}

	c.JSON(200, TermsDeleteResponse{
		Success: true,
	})
	return nil
}
