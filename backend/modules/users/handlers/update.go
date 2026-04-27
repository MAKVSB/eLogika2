package handlers

import (
	"fmt"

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

// @Description Request to create new user
type UserUpdateRequest struct {
	DegreeBefore string                      `json:"degreeBefore"`                    // Degree before name
	FirstName    string                      `json:"firstName" binding:"required"`    // First name
	FamilyName   string                      `json:"familyName" binding:"required"`   // (Family) Last name
	DegreeAfter  string                      `json:"degreeAfter"`                     // Degree after name
	Username     string                      `json:"username" binding:"required"`     // Username
	Email        string                      `json:"email" binding:"required"`        // Email of the user
	Notification models.NotificationSettings `json:"notification" binding:"required"` // Notification setting
	Type         enums.UserTypeEnum          `json:"type" binding:"required"`         // System-wide user permissions
	Version      uint                        `json:"version" binding:"required"`      // Version signature to prevent concurrency problems
}

// @Description Newly created user
type UserUpdateResponse struct {
	Data dtos.UserDTO `json:"data"`
}

// @Summary Modify user
// @Tags Users
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param userId path int true "ID of the updated user"
// @Param body body UserUpdateRequest true "New data for user"
// @Success 200 {object} UserUpdateResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 422 {object} common.ErrorResponse "Data validation errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/users/{userId} [put]
func UserUpdate(app *app.App, c *gin.Context, userData authdtos.LoggedUserDTO) *common.ErrorResponse {
	// Load request data
	err, params, reqData := utils.GetRequestData[
		struct {
			UserID *uint `uri:"userId"`
		},
		UserUpdateRequest,
	](c)
	if err != nil {
		return err
	}

	// TODO validate from here
	updatingUser := userData.ID

	// check permissions
	if userData.Type == enums.UserTypeAdmin {
		if params.UserID != nil {
			updatingUser = *params.UserID
		}
	} else {
		return &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
		}
	}

	if err := utils.Transaction(initializers.DB, func(tx *gorm.DB) error {
		var user models.User
		if err := tx.First(&user, updatingUser).Error; err != nil {
			return &common.ErrorResponse{
				Code:    404,
				Message: "Failed to load user",
			}
		}

		if user.Version != reqData.Version {
			return &common.ErrorResponse{
				Code:    409,
				Message: "Version mismatched",
			}
		}

		// Update only selected values
		switch user.IdentityProvider {
		case enums.IdentityProviderInternal:
			if userData.Type == enums.UserTypeAdmin {
				user.Type = reqData.Type
				user.Username = reqData.Username
				user.Email = reqData.Email
			}
			user.DegreeBefore = reqData.DegreeBefore
			user.FirstName = reqData.FirstName
			user.FamilyName = reqData.FamilyName
			user.DegreeAfter = reqData.DegreeAfter
		case enums.IdentityProviderVSB:
			if userData.Type == enums.UserTypeAdmin {
				user.Type = reqData.Type
				user.Username = reqData.Username
				user.Email = reqData.Email
				user.DegreeBefore = reqData.DegreeBefore
				user.FirstName = reqData.FirstName
				user.FamilyName = reqData.FamilyName
				user.DegreeAfter = reqData.DegreeAfter
			}
		default:
			panic(fmt.Sprintf("unexpected enums.IdentityProviderEnum: %#v", user.IdentityProvider))
		}

		user.Version = user.Version + 1
		user.Notification = reqData.Notification

		if err := tx.Save(&user).Error; err != nil {
			return &common.ErrorResponse{
				Code:    500,
				Message: "Failed to update user",
			}
		}

		return nil
	}); err != nil {
		return err
	}

	var user *models.User
	if err := initializers.DB.
		First(&user, updatingUser).Error; err != nil {
		return &common.ErrorResponse{
			Code:    500,
			Message: "Failed to fetch updated data",
		}
	}

	c.JSON(200, UserUpdateResponse{
		Data: dtos.UserDTO{}.From(user),
	})
	return nil
}
