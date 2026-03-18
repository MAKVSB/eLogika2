package handlers

import (
	"time"

	"elogika.vsb.cz/backend/auth"
	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/modules/emails/dtos"
	"elogika.vsb.cz/backend/repositories"
	"elogika.vsb.cz/backend/services"
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// @Description Request to insert new email into queue
type EmailInsertRequest struct {
	Subject      string                   `json:"subject"`
	Body         string                   `json:"body"`
	ScheduledFor time.Time                `json:"scheduledFor"`
	Recipients   []dtos.EmailRecipientDTO `json:"recipients"`
}

// @Description Newly created support ticket
type EmailInsertResponse struct {
	Data dtos.EmailMessageDTO `json:"data"`
}

// @Summary Add new email into queue
// @Tags Emails
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param body body EmailInsertRequest true "New data for support ticket"
// @Success 200 {object} EmailInsertResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 422 {object} common.ErrorResponse "Data validation errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/emails/{courseId} [post]
func EmailInsert(c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, params, reqData := utils.GetRequestData[
		struct {
			CourseID *uint `uri:"courseId"`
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

	// Check role validity
	if params.CourseID == nil {
		if userData.Type != enums.UserTypeAdmin {
			return &common.ErrorResponse{
				Code:    403,
				Message: "Not enough permissions",
			}
		}
	} else {
		if err := auth.GetClaimCourseRole(userData, *params.CourseID, userRole); err != nil {
			return err
		}
	}

	if userRole == enums.CourseUserRoleStudent {
		return &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
		}
	}

	emailSrv := services.NewMailService(repositories.NewEmailRepository())

	var email *models.EmailMessage
	if err := utils.Transaction(initializers.DB, func(tx *gorm.DB) error {
		email = &models.EmailMessage{
			ID:           0,
			SenderID:     &userData.ID,
			CourseID:     params.CourseID,
			ReplyTo:      userData.Email,
			Subject:      reqData.Subject,
			Body:         reqData.Body,
			ScheduledFor: reqData.ScheduledFor,
		}

		if err := initializers.DB.Save(&email).Error; err != nil {
			return &common.ErrorResponse{
				Code:    500,
				Message: "Failed to save email",
			}
		}

		for _, recipientUser := range reqData.Recipients {
			user, err := emailSrv.CheckCanSendMail(initializers.DB, params.CourseID, recipientUser.RecipientId, userData.ID, userRole)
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

		return nil
	}); err != nil {
		return err
	}

	email, err = emailSrv.GetSentEmail(initializers.DB, email.ID, params.CourseID, userData.ID, userRole, nil, true)
	if err != nil {
		return err
	}

	c.JSON(200, EmailInsertResponse{
		Data: dtos.EmailMessageDTO{}.From(email),
	})

	return nil
}
