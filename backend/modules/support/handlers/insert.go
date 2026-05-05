package handlers

import (
	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/modules/support/dtos"
	"elogika.vsb.cz/backend/utils"
	"elogika.vsb.cz/backend/utils/tiptap"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// @Description Request to insert new support ticket
type SupportTicketInsertRequest struct {
	Name    string                `json:"name" binding:"required" validate:"min=1,max=100"`
	Content *models.TipTapContent `json:"content" binding:"required" ts_type:"JSONContent"`
	Solved  bool                  `json:"solved"`
	URL     string                `json:"url"`
}

// @Description Newly created support ticket
type SupportTicketInsertResponse struct {
	Data dtos.SupportTicketDTO `json:"data"`
}

// @Summary Create new ticket
// @Description Adds new ticket as a child of `parentId`
// @Tags SupportTickets
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param body body SupportTicketInsertRequest true "New data for support ticket"
// @Success 200 {object} SupportTicketInsertResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 422 {object} common.ErrorResponse "Data validation errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/support [post]
func SupportTicketInsert(app *app.App, c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, _, reqData := utils.GetRequestData[
		any,
		SupportTicketInsertRequest,
	](c)
	if err != nil {
		return err
	}

	ticket := &models.SupportTicket{
		Name:        reqData.Name,
		Content:     reqData.Content,
		Solved:      reqData.Solved,
		CreatedByID: userData.ID,
		URL:         reqData.URL,
	}

	if err := utils.Transaction(initializers.DB, func(tx *gorm.DB) error {
		if err := tx.Save(&ticket).Error; err != nil {
			return &common.ErrorResponse{
				Code:    500,
				Message: "Failed to save ticket",
			}
		}

		err = tiptap.FindAndSaveRelations(tx, userData.ID, reqData.Content, &ticket, "ContentFiles")
		if err != nil {
			return err
		}

		if err := tx.Save(&ticket).Error; err != nil {
			return &common.ErrorResponse{
				Code:    500,
				Message: "Failed to update support ticket",
			}
		}

		return nil
	}); err != nil {
		return err
	}

	isAdmin := userRole == enums.CourseUserRoleAdmin && userData.Type == enums.UserTypeAdmin
	ticket, err = app.SupportTicketSrv.GetSupportTicketByID(initializers.DB, ticket.ID, userData.ID, isAdmin, nil, true)
	if err != nil {
		return err
	}

	filesToken, err := utils.GetFilesToken(c, userData.ID, ticket.ContentFiles)
	if err != nil {
		return err
	}

	c.JSON(200, SupportTicketInsertResponse{
		Data: dtos.SupportTicketDTO{}.From(ticket, filesToken, isAdmin),
	})

	return nil
}
