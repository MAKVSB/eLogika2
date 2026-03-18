package handlers

import (
	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
)

type PushTokenDeleteRequest struct {
	Token string `json:"token"` // Degree before name
}

type PushTokenDeleteResponse struct {
	Success bool `json:"success"`
}

// @Summary Deletes push token
// @Tags Users
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param body body PushTokenDeleteRequest true "New data for user"
// @Success 200 {object} PushTokenDeleteResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 422 {object} common.ErrorResponse "Data validation errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/users/self [put]
func PushTokenDelete(c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, _, reqData := utils.GetRequestData[
		any,
		PushTokenDeleteRequest,
	](c)
	if err != nil {
		return err
	}

	// TODO validate from here

	if err := initializers.DB.Where("token = ?", reqData.Token).Delete(&models.PushToken{}).Error; err != nil {
		return &common.ErrorResponse{
			Code:    500,
			Message: "Failed to remove token user",
		}
	}

	c.JSON(200, PushTokenDeleteResponse{
		Success: true,
	})

	return nil
}
