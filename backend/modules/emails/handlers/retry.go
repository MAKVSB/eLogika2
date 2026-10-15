package handlers

import (
	"time"

	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/modules/emails/dtos"
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// // @Description Retry email
type EmailRetryResponse struct {
	Data dtos.EmailRecipientDTO `json:"data"`
}

// @Summary Retry email message
// @Description Retrys email content content
// @Tags Emails
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param courseID path int true "ID of the related course"
// @Param emailID path int true "ID of the edited email"
// @Param recipientID path int true "ID of the edited email"
// @Success 200 {object} EmailRetryResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 422 {object} common.ErrorResponse "Data validation errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/emails/{courseId}/{emailId}/retry/{recipientId} [post]
func EmailRetry(app *app.App, c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, params, _ := utils.GetRequestData[
		struct {
			CourseID    *uint `uri:"courseId"`
			EmailID     uint  `uri:"emailId"`
			RecipientID uint  `uri:"recipientId"`
		},
		any,
	](c)
	if err != nil {
		return err
	}
	if *params.CourseID == 0 {
		params.CourseID = nil
	}

	// TODO validate from here

	if userRole == enums.CourseUserRoleStudent {
		return &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
			Details: "Code: 62",
		}
	}

	if err := utils.Transaction(initializers.DB, func(tx *gorm.DB) error {
		recipient, err := app.MailSrv.GetRecipient(initializers.DB, params.CourseID, params.EmailID, params.RecipientID)
		if err != nil {
			return err
		}

		if recipient.Status == enums.EmailQueueStatusFailed {
			recipient.Status = enums.EmailQueueStatusPending
			recipient.RetryCount = 0
			recipient.EventLog = append(recipient.EventLog, models.EmailRecipientEvent{
				Time:    time.Now(),
				Message: "Sending manually retried",
			})
		}

		if err := initializers.DB.Save(&recipient).Error; err != nil {
			return &common.ErrorResponse{
				Code:    500,
				Message: "Failed to save email",
			}
		}

		return nil
	}); err != nil {
		return err
	}

	recipient, err := app.MailSrv.GetRecipient(initializers.DB, params.CourseID, params.EmailID, params.RecipientID)
	if err != nil {
		return err
	}

	c.JSON(200, EmailRetryResponse{
		Data: dtos.EmailRecipientDTO{}.From(recipient),
	})

	return nil
}
