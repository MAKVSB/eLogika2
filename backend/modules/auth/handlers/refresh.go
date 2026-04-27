package handlers

import (
	"strings"

	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/auth/tokens"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/repositories"
	"elogika.vsb.cz/backend/services"
	"github.com/gin-gonic/gin"
)

// @Description Access token
type RefreshResponse struct {
	AccessToken string `json:"accessToken"`
}

// @Summary User refresh
// @Tags Auth
// @Produce  json
// @Success 200 {object} RefreshResponse "Successful operation"
// @Failure 401 {object} common.ErrorResponse "Unauthorised"
// @Failure 422 {object} common.ErrorResponse "Data validation errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/auth/refresh [post]
func Refresh(app *app.App, c *gin.Context) *common.ErrorResponse {
	// Parse refresh token
	refreshToken := tokens.RefreshToken{}
	err := refreshToken.Get(c, false)
	if err != nil {
		return err
	}
	if refreshToken.IsRevoked() {
		return &common.ErrorResponse{
			Code:    401,
			Message: "Refresh token revoked",
		}
	}

	// Parse access token
	accessToken := tokens.AccessToken{}

	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		return &common.ErrorResponse{
			Code:    500,
			Message: "Missing token header",
		}
	}

	if strings.HasPrefix(authHeader, "Bearer at_") {
		// I dont particulary care if access token is expired here
		err := accessToken.Parse(strings.TrimPrefix(authHeader, "Bearer at_"), true)
		if err != nil {
			return err
		}
	} else {
		return &common.ErrorResponse{
			Code:    500,
			Message: "Invalid token format",
		}
	}

	// Get updated user state and permissions
	var user models.User
	if err := initializers.DB.
		Preload("UserCourses.Course").
		Where("id = ?", refreshToken.UserID).First(&user).Error; err != nil {
		return &common.ErrorResponse{
			Code:    401,
			Message: "Invalid credentials",
		}
	}

	courseService := services.NewCourseService(repositories.NewCourseRepository())
	courses, err := courseService.GetUserCourses(initializers.DB, user.ID, &user.Type, false)
	if err != nil {
		return &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
		}
	}

	user.UserCourses = courses

	loggedUser := dtos.LoggedUserDTO{}.From(&user)

	// Revoke old and issue new access and refresh token
	newRefreshToken := &tokens.RefreshToken{}
	newAccessToken := &tokens.AccessToken{}
	newRefreshTokenStr, _ := newRefreshToken.New(loggedUser)
	newAccessTokenStr, _ := newAccessToken.New(loggedUser)
	refreshToken.Invalidate()
	accessToken.Invalidate()

	c.SetCookie(
		"refresh_token",
		newRefreshTokenStr,
		int(initializers.GlobalAppConfig.REFRESH_LENGTH.Seconds()),
		"/",
		"",
		false,
		true,
	)
	c.JSON(200, RefreshResponse{
		AccessToken: newAccessTokenStr,
	})

	return nil
}
