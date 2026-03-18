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
)

// @Description Request to get valid recipients
type EmailGetRecipientsRequest struct {
	CourseId  *uint   `json:"courseId"`
	ClassId   *uint   `json:"classId"`
	UserLogin *string `json:"userLogin"`
}

// @Description Newly created support ticket
type EmailGetRecipientsResponse struct {
	Recipients []dtos.EmailRecipientDTO `json:"recipients"`
}

// @Summary Get available recipients
// @Tags Emails
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param body body EmailGetRecipientsRequest true "New data for support ticket"
// @Success 200 {object} EmailGetRecipientsResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 422 {object} common.ErrorResponse "Data validation errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/emails/{courseId}/recipients [get]
func GetRecipients(c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, params, reqData := utils.GetRequestData[
		struct {
			CourseID *uint `uri:"courseId"`
		},
		EmailGetRecipientsRequest,
	](c)
	if err != nil {
		return err
	}

	// Check role validity
	if err := auth.GetClaimCourseRole(userData, *params.CourseID, userRole); err != nil {
		return err
	}

	if userRole == enums.CourseUserRoleStudent {
		return &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
		}
	}

	var foundUsers []*models.User

	if reqData.UserLogin != nil {
		// Get user by login
		if err := initializers.DB.
			Where("username = ?", reqData.UserLogin).
			First(&foundUsers).Error; err != nil {
			return &common.ErrorResponse{
				Code:    404,
				Message: "User not found",
			}
		}
	} else if reqData.ClassId != nil {
		// Get all class users
		if err := initializers.DB.
			Joins("INNER JOIN class_students ON class_students.user_id = users.id AND class_students.class_id = ?", reqData.ClassId).
			Find(&foundUsers).Error; err != nil {
			return &common.ErrorResponse{
				Code:    404,
				Message: "Failed to fetch users",
			}
		}
	} else if reqData.CourseId != nil {
		// Get all accessible course users
		if err := initializers.DB.
			Joins("INNER JOIN course_users ON course_users.user_id = users.id AND course_users.course_id = ?", reqData.CourseId).
			Find(&foundUsers).Error; err != nil {
			return &common.ErrorResponse{
				Code:    404,
				Message: "Failed to fetch users",
			}
		}
	} else {
		return &common.ErrorResponse{
			Code:    409,
			Message: "Failed to fetch users",
			Details: "At least one parameter must be filled",
		}
	}

	emailSrv := services.NewMailService(repositories.NewEmailRepository())

	var recipients []dtos.EmailRecipientDTO
	for _, foundUser := range foundUsers {
		user, err := emailSrv.CheckCanSendMail(initializers.DB, params.CourseID, foundUser.ID, userData.ID, userRole)
		if err != nil {
			continue
		}

		utils.DebugPrintJSON(user)

		recipients = append(recipients, dtos.EmailRecipientDTO{
			ID:              0,
			CreatedAt:       time.Time{},
			RecipientId:     user.ID,
			Recipient:       dtos.EmailUserDTO{}.FromSender(user),
			Status:          enums.EmailQueueStatusNew,
			LastSendAttempt: nil,
			RetryCount:      0,
			EventLog:        []models.EmailRecipientEvent{},
		})
	}

	c.JSON(200, EmailGetRecipientsResponse{
		Recipients: recipients,
	})

	return nil
}
