package middlewares

import (
	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/auth/tokens"
	"elogika.vsb.cz/backend/modules/common"
)

// LoadApiTokenUserData loads current user state and course permissions from
// the database, so API tokens never rely on permissions frozen at issue time.
func LoadApiTokenUserData(app *app.App, t *tokens.ApiToken) *common.ErrorResponse {
	var user models.User
	if err := initializers.DB.Where("id = ?", t.UserID).First(&user).Error; err != nil {
		return &common.ErrorResponse{
			Code:    401,
			Message: "Token user not found",
		}
	}

	courses, err := app.CourseSrv.GetUserCourses(initializers.DB, user.ID, &user.Type, false)
	if err != nil {
		return &common.ErrorResponse{
			Code:    403,
			Message: "Failed to load user permissions",
		}
	}
	user.UserCourses = courses

	t.UserData = dtos.LoggedUserDTO{}.From(&user)
	return nil
}
