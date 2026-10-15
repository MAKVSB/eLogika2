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

type SupportTicketDeleteResponse struct {
	Success bool `json:"success"`
}

// @Summary Delete support ticket
// @Description Deletes support ticket
// @Tags SupportTickets
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param ticketId path int true "ID of the edited support ticket"
// @Success 200 {object} SupportTicketDeleteResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 422 {object} common.ErrorResponse "Data validation errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/support/{ticketId} [delete]
func SupportTicketDelete(app *app.App, c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, params, _ := utils.GetRequestData[
		struct {
			TicketID uint `uri:"ticketId" binding:"required"`
		},
		any,
	](c)
	if err != nil {
		return err
	}

	// TODO validate from here

	if userRole == enums.CourseUserRoleAdmin && userData.Type == enums.UserTypeAdmin {
		if err := utils.Transaction(initializers.DB, func(tx *gorm.DB) error {
			ticket, err := app.SupportTicketSrv.GetSupportTicketByID(tx, params.TicketID, userData.ID, true, nil, false)
			if err != nil {
				return err
			}

			if err := tx.Delete(&ticket).Error; err != nil {
				return &common.ErrorResponse{
					Code:    500,
					Message: "Failed to update support ticket",
				}
			}

			return nil
		}); err != nil {
			return err
		}
	} else {
		return &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
			Details: "Code: 67",
		}
	}

	c.JSON(200, SupportTicketDeleteResponse{
		Success: true,
	})
	return nil
}
