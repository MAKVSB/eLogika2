package handlers

import (
	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/initializers"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
)

// @Summary Updates elogika services.
// @Tags System
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/settings/update [post]
func Update(app *app.App, c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, _, _ := utils.GetRequestData[
		any,
		any,
	](c)
	if err != nil {
		return err
	}

	if userData.Type != enums.UserTypeAdmin {
		return &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
			Details: "Code: 64",
		}
	}

	if err := launchDetached(initializers.GlobalAppConfig.UPDATER_PATH); err != nil {
		return &common.ErrorResponse{
			Code:    500,
			Message: "Failed to launch updater",
			Details: err.Error(),
		}
	}

	return nil
}
