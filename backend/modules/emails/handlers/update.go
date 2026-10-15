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

// @Description Request to update new email into queue
type EmailUpdateRequest struct {
	Subject      string                   `json:"subject" validate:"min=1,max=50"`
	Body         string                   `json:"body"`
	ScheduledFor time.Time                `json:"scheduledFor"`
	Recipients   []dtos.EmailRecipientDTO `json:"recipients"` // Only new recipients
}

// // @Description Updated email
type EmailUpdateResponse struct {
	Data dtos.EmailMessageDTO `json:"data"`
}

// @Summary Update email message
// @Description Updates email content content
// @Tags Emails
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param courseID path int true "ID of the related course"
// @Param emailID path int true "ID of the edited email"
// @Param body body EmailUpdateRequest true "New data for email"
// @Success 200 {object} EmailUpdateResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 422 {object} common.ErrorResponse "Data validation errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/emails/{courseId}/{emailId} [put]
func EmailUpdate(app *app.App, c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, params, reqData := utils.GetRequestData[
		struct {
			CourseID *uint `uri:"courseId"`
			EmailID  uint  `uri:"emailId"`
		},
		EmailInsertRequest,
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
			Details: "Code: 57",
		}
	}

	if err := utils.Transaction(initializers.DB, func(tx *gorm.DB) error {
		email, err := app.MailSrv.GetSentEmail(initializers.DB, params.EmailID, params.CourseID, userData.ID, userRole, nil, true)
		if err != nil {
			return err
		}

		edited := false
		if email.Subject != reqData.Subject {
			email.Subject = reqData.Subject
			edited = true
		}

		if email.Body != reqData.Body {
			email.Body = reqData.Body
			edited = true
		}

		originalScheduledFor := email.ScheduledFor
		if email.ScheduledFor.UnixMilli() != reqData.ScheduledFor.UnixMilli() {
			email.ScheduledFor = reqData.ScheduledFor
			edited = true
		}

		if edited && originalScheduledFor.Before(time.Now()) {
			return &common.ErrorResponse{
				Code:    409,
				Message: "Sent emails cannot be edited.",
			}
		}

		if err := initializers.DB.Omit("Recipients").Save(&email).Error; err != nil {
			return &common.ErrorResponse{
				Code:    500,
				Message: "Failed to save email",
			}
		}

		for _, rec := range reqData.Recipients {
			if rec.ID == 0 {
				user, err := app.MailSrv.CheckCanSendMail(initializers.DB, params.CourseID, rec.RecipientId, userData.ID, userRole)
				if err != nil {
					return err
				}

				recipient := &models.EmailRecipient{
					MessageID:       email.ID,
					RecipientID:     user.ID,
					EmailAddress:    user.Email,
					Status:          enums.EmailQueueStatusPending,
					LastSendAttempt: nil,
					RetryCount:      0,
					EventLog:        []models.EmailRecipientEvent{},
				}

				if err := initializers.DB.Save(&recipient).Error; err != nil {
					return &common.ErrorResponse{
						Code:    500,
						Message: "Failed to save recipient",
					}
				}
			}
		}
		return nil
	}); err != nil {
		return err
	}

	email, err := app.MailSrv.GetSentEmail(initializers.DB, params.EmailID, params.CourseID, userData.ID, userRole, nil, true)
	if err != nil {
		return err
	}

	c.JSON(200, EmailInsertResponse{
		Data: dtos.EmailMessageDTO{}.From(email),
	})

	return nil
}
