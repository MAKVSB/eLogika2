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
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// @Description Request to create new user
type UserChangePassRequest struct {
	OldPassword *string `json:"oldPassword"` // First name
	NewPassword *string `json:"newPassword"` // (Family) Last name
	Generate    bool    `json:"generate"`    // Username
}

// @Description Newly created user
type UserChangePassResponse struct {
	Success bool `json:"success"`
}

// @Summary Modify or generate user password
// @Tags Users
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param userId path int true "ID of the updated user"
// @Param body body UserChangePassRequest true "New data for user"
// @Success 200 {object} UserChangePassResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 422 {object} common.ErrorResponse "Data validation errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/users/{userId}/password [put]
func ChangePass(app *app.App, c *gin.Context, userData authdtos.LoggedUserDTO) *common.ErrorResponse {
	// Load request data
	err, params, reqData := utils.GetRequestData[
		struct {
			UserID *uint `uri:"userId"`
		},
		UserChangePassRequest,
	](c)
	if err != nil {
		return err
	}

	if params.UserID == nil || *params.UserID == 0 {
		// If user == self, or == 0 reuqest is for changing own password

		if reqData.NewPassword == nil || reqData.OldPassword == nil {
			return &common.ErrorResponse{
				Code:    409,
				Message: "Failed to change password",
				Details: "Old password and new password must be set",
			}
		}

		return utils.Transaction(initializers.DB, func(tx *gorm.DB) error {
			var user models.User
			if err := tx.First(&user, userData.ID).Error; err != nil {
				return &common.ErrorResponse{
					Code:    404,
					Message: "Failed to load user",
					Details: "User not found",
				}
			}

			if !app.UserSrv.CheckPasswordHash(*reqData.OldPassword, user.Password) {
				return &common.ErrorResponse{
					Code:    401,
					Message: "Invalid credentials",
					Details: "Old password does not match",
					FormErrors: common.ErrorObject{
						"oldPassword": "Password is incorrect",
					},
				}
			}

			passValid, passError := app.UserSrv.PasswordCheck(*reqData.NewPassword, &user)
			if !passValid {
				return &common.ErrorResponse{
					Code:    401,
					Message: "Invalid credentials",
					Details: "New password is not secure enough",
					FormErrors: common.ErrorObject{
						"newPassword":    passError,
						"newPasswordRep": passError,
					},
				}
			}

			newPassHash, err := app.UserSrv.HashPassword(*reqData.NewPassword)
			if err != nil {
				return &common.ErrorResponse{
					Code:    500,
					Details: "Failed to hash password",
				}
			}

			if err := tx.Model(&user).Where("id = ?", user.ID).Update("password", newPassHash).Error; err != nil {
				return &common.ErrorResponse{
					Code:    500,
					Message: "Failed to save user data",
				}
			}

			c.JSON(200, UserChangePassResponse{
				Success: true,
			})
			return nil
		})
	} else {
		if userData.Type != enums.UserTypeAdmin {
			return &common.ErrorResponse{
				Code:    403,
				Message: "Not enough permissions",
				Details: "Code: 83",
			}
		}

		return utils.Transaction(initializers.DB, func(tx *gorm.DB) error {
			var user models.User
			if err := tx.First(&user, params.UserID).Error; err != nil {
				return &common.ErrorResponse{
					Code:    404,
					Message: "Failed to load user",
					Details: "User not found",
				}
			}

			newPassword := app.UserSrv.GeneratePassword(&user)
			newPassHash, err := app.UserSrv.HashPassword(newPassword)
			if err != nil {
				return &common.ErrorResponse{
					Code:    500,
					Details: "Failed to hash password",
				}
			}

			if err := tx.Model(&user).Where("id = ?", params.UserID).Update("password", newPassHash).Error; err != nil {
				return &common.ErrorResponse{
					Code:    500,
					Message: "Failed to save user data",
				}
			}

			email := &models.EmailMessage{
				CreatedAt: time.Now(),
				Subject:   "eLogika - Password has been changed",
				Body: strings.Join([]string{
					"Dear " + user.FullName() + ",",
					"Your password has been changed by administrator " + userData.FullName(),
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

			c.JSON(200, UserChangePassResponse{
				Success: true,
			})

			return nil
		})
	}
}
