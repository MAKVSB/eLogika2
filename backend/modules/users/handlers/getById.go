package handlers

import (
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

// @Description User data
type UserGetByIdResponse struct {
	Data dtos.UserDTO `json:"data"`
}

// @Summary Get user by id
// @Tags Users
// @Security ApiKeyAuth
// @Produce  json
// @Param userId path int true "ID of the requested user"
// @Success 200 {object} UserGetByIdResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/users/{userId} [get]
func GetByID(app *app.App, c *gin.Context, userData authdtos.LoggedUserDTO) *common.ErrorResponse {
	// Load request data
	err, params, _ := utils.GetRequestData[
		struct {
			UserID *uint `uri:"userId"`
		},
		any,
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
			Details: "Code: 118",
		}
	}

	var user models.User
	if err := initializers.DB.
		Preload("UserCourses").
		Preload("UserCourses.Course").
		Preload("ApiTokens", func(db *gorm.DB) *gorm.DB {
			return db.
				Where("token_type = ?", enums.JWTTokenTypeApi).
				Where("expires_at > ?", time.Now()).
				Where("revoked_at IS NULL")
		}).
		First(&user, updatingUser).Error; err != nil {
		return &common.ErrorResponse{
			Code:    404,
			Message: "Failed to fetch user",
		}
	}

	c.JSON(200, UserGetByIdResponse{
		Data: dtos.UserDTO{}.From(&user),
	})
	return nil
}
