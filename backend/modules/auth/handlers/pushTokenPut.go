package handlers

import (
	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type PushTokenPutRequest struct {
	Token string `json:"token"` // Degree before name
}

type PushTokenPutResponse struct {
	Success bool `json:"success"`
}

// @Summary Add push token to user
// @Tags Users
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param body body PushTokenPutRequest true "New data for user"
// @Success 200 {object} PushTokenPutResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 422 {object} common.ErrorResponse "Data validation errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/users/self [put]
func PushTokenPut(c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, _, reqData := utils.GetRequestData[
		any,
		PushTokenPutRequest,
	](c)
	if err != nil {
		return err
	}

	// TODO validate from here

	err = utils.Transaction(initializers.DB, func(tx *gorm.DB) error {
		if err := tx.Where("token = ?", reqData.Token).Delete(&models.PushToken{}).Error; err != nil {
			return &common.ErrorResponse{
				Code:    500,
				Message: "Failed to remove token user",
			}
		}

		pushToken := models.PushToken{
			UserID: userData.ID,
			Token:  reqData.Token,
		}

		if err := tx.Save(&pushToken).Error; err != nil {
			return &common.ErrorResponse{
				Code:    500,
				Message: "Failed to update user",
			}
		}

		return nil
	})
	if err != nil {
		return err
	}

	c.JSON(200, PushTokenPutResponse{
		Success: true,
	})

	return nil
}
