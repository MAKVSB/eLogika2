package handlers

import (
	"regexp"
	"strconv"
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
	DegreeBefore string                      `json:"degreeBefore" validate:"max=20"`                        // Degree before name
	FirstName    string                      `json:"firstName" binding:"required" validate:"min=1,max=50"`  // First name
	FamilyName   string                      `json:"familyName" binding:"required" validate:"min=1,max=50"` // (Family) Last name
	DegreeAfter  string                      `json:"degreeAfter" validate:"max=20"`                         // Degree after name
	Username     string                      `json:"username" binding:"required" validate:"min=1,max=120"`  // Username
	Email        string                      `json:"email" binding:"required" validate:"min=1,max=100"`     // Email of the user
	Notification models.NotificationSettings `json:"notification" binding:"required"`                       // Notification setting
	Type         enums.UserTypeEnum          `json:"type" binding:"required"`                               // System-wide user permissions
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

	// SSO pattern matching
	vsbPattern := `^[a-zA-Z0-9._%+-]+@vsb\.cz$`
	matched, err2 := regexp.MatchString(vsbPattern, reqData.Email)
	if err2 != nil {
		return &common.ErrorResponse{
			Code:    500,
			Message: "Error parsing email regex",
		}
	}
	if matched {
		utils.DebugPrintJSON("matched")
		utils.DebugPrintJSON(app.InbusSrv)
		data, err := app.InbusSrv.GetUserIdentityByLogin(reqData.Username)
		if err != nil {
			return &common.ErrorResponse{
				Code:    404,
				Message: "User with this login could not be found",
				FormErrors: common.ErrorObject{
					"username": "User with this login could not be found in SSO",
				},
			}
		}

		// Check if user with this SSO id does not exists
		var sameSSOUserCount int64
		sameSSOUserErr := initializers.DB.Model(models.User{}).Where("identity_provider = ? and identity_provider_id = ?", enums.IdentityProviderVSB, strconv.Itoa(int(data.PersonId))).Count(&sameSSOUserCount).Error
		if sameSSOUserErr != nil || sameSSOUserCount != 0 {
			utils.DebugPrintJSON(sameSSOUserErr)
			utils.DebugPrintJSON(sameSSOUserCount)
			return &common.ErrorResponse{
				Code:    409,
				Message: "User with this SSO account already exists",
				FormErrors: common.ErrorObject{
					"username": "User with this SSO account already exists in eLogika",
				},
			}
		}

		user.IdentityProvider = enums.IdentityProviderVSB
		user.IdentityProviderID = string(data.PersonId)
		user.DegreeBefore = data.DegreeBefore
		user.FirstName = data.FirstName
		user.FamilyName = data.SecondName
		user.DegreeAfter = data.DegreeAfter
	} else {
		user.IdentityProvider = enums.IdentityProviderInternal
		user.IdentityProviderID = ""
	}

	return utils.Transaction(initializers.DB, func(tx *gorm.DB) error {
		if user.IdentityProvider == enums.IdentityProviderInternal {
			// Generate password
			newPassword := app.UserSrv.GeneratePassword(&user)
			newPassHash, err2 := app.UserSrv.HashPassword(newPassword)
			if err2 != nil {
				return &common.ErrorResponse{
					Code:    500,
					Details: "Failed to hash password",
				}
			}
			user.Password = newPassHash

			//Send email
			email := &models.EmailMessage{
				CreatedAt: time.Now(),
				Subject:   "eLogika - Password has been changed",
				Body: strings.Join([]string{
					"Dear " + user.FullName() + ",",
					"An account has been created for you by " + userData.FullName(),
					"",
					"Your temporary password is: " + newPassword,
					"",
					"You are required to change the password once you login is your user settings.",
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
