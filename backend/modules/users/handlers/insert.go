package handlers

import (
	"strings"
	"time"

	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/modules/users/dtos"
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// @Description Request to insert new user
type UserInsertRequest struct {
	DegreeBefore string                      `json:"degreeBefore"`                    // Degree before name
	FirstName    string                      `json:"firstName" binding:"required"`    // First name
	FamilyName   string                      `json:"familyName" binding:"required"`   // (Family) Last name
	DegreeAfter  string                      `json:"degreeAfter"`                     // Degree after name
	Username     string                      `json:"username" binding:"required"`     // Username
	Email        string                      `json:"email" binding:"required"`        // Email of the user
	Notification models.NotificationSettings `json:"notification" binding:"required"` // Notification setting
	Type         enums.UserTypeEnum          `json:"type" binding:"required"`         // System-wide user permissions
}

// @Description Newly created user
type UserInsertResponse struct {
	Data dtos.UserDTO `json:"data"`
}

// @Summary Create new user
// @Tags Users
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param body body UserInsertRequest true "New data for user"
// @Success 200 {object} UserInsertResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 422 {object} common.ErrorResponse "Data validation errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/users/ [post]
func UserInsert(app *app.App, c *gin.Context, userData authdtos.LoggedUserDTO) *common.ErrorResponse {
	// Load request data
	err, _, reqData := utils.GetRequestData[
		any,
		UserInsertRequest,
	](c)
	if err != nil {
		return err
	}

	// TODO validate from here

	// check permissions
	if userData.Type != enums.UserTypeAdmin {
		return &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
		}
	}

	user := models.User{
		ID:               0,
		Version:          1,
		DegreeBefore:     reqData.DegreeBefore,
		FirstName:        reqData.FirstName,
		FamilyName:       reqData.FamilyName,
		DegreeAfter:      reqData.DegreeAfter,
		Username:         reqData.Username,
		Email:            reqData.Email,
		Type:             reqData.Type,
		IdentityProvider: enums.IdentityProviderInternal,
		Notification:     reqData.Notification,
	}

	newPassword := app.UserSrv.GeneratePassword(&user)
	newPassHash, err2 := app.UserSrv.HashPassword(newPassword)
	if err2 != nil {
		return &common.ErrorResponse{
			Code:    500,
			Details: "Failed to hash password",
		}
	}
	user.Password = newPassHash

	return utils.Transaction(initializers.DB, func(tx *gorm.DB) error {
		email := &models.EmailMessage{
			CreatedAt: time.Now(),
			Subject:   "eLogika - Password has been changed",
			Body: strings.Join([]string{
				"Dear " + user.FullName() + ",",
				"An account has been created for you by " + userData.FullName(),
				"",
				"Your temporary password is: " + newPassword,
				"",
				"You are required to change the password once you login.",
				"",
				"This is an automated notification. Please do not reply to this email.",
				"",
				"Best regards,",
				"eLogika System",
			}, "\n"),
			ScheduledFor: time.Now(),
			Recipients: []*models.EmailRecipient{
				{
					RecipientID:  user.ID,
					EmailAddress: user.Email,
					Status:       enums.EmailQueueStatusPending,
				},
			},
		}

		if err := tx.Save(&email).Error; err != nil {
			return &common.ErrorResponse{
				Code:    500,
				Message: "Failed to save user data",
			}
		}

		if err := tx.Save(&user).Error; err != nil {
			return &common.ErrorResponse{
				Code:    500,
				Message: "Failed to insert user",
			}
		}

		if err := tx.
			First(&user, user.ID).Error; err != nil {
			return &common.ErrorResponse{
				Code:    500,
				Message: "Failed to fetch updated data",
			}
		}

		c.JSON(200, UserInsertResponse{
			Data: dtos.UserDTO{}.From(&user),
		})

		return nil
	})
}
