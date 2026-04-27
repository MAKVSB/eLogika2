package auth_strategies

import (
	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/auth/tokens"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"github.com/gin-gonic/gin"
)

type AuthRequest struct {
	IdentityProvider enums.IdentityProviderEnum `json:"provider,omitempty"`
	// INT
	Email    string `json:"email,omitempty"`    // User email
	Password string `json:"password,omitempty"` // User password
	// VSB-CAS
	Ticket string `json:"token,omitempty"` // User password
}

type AuthResponse struct {
	AccessToken string `json:"accessToken,omitempty"`
	RedirectUrl string `json:"redirectUrl,omitempty"`
}

type AuthStrategyI interface {
	Authenticate(app *app.App, c *gin.Context, authData *AuthRequest) (*AuthResponse, *common.ErrorResponse)
}

type AuthFactory struct {
}

func (ar AuthFactory) GetStrategy(providerName enums.IdentityProviderEnum) AuthStrategyI {
	switch providerName {
	case enums.IdentityProviderInternal:
		return AuthStrategyInt{}
	case enums.IdentityProviderVSB:
		return AuthStrategyVsb{}
	default:
		return AuthStrategyInt{}
	}
}

func AuthenticateCommon(app *app.App, c *gin.Context, user *models.User) (*AuthResponse, *common.ErrorResponse) {
	courses, err2 := app.CourseSrv.GetUserCourses(initializers.DB, user.ID, &user.Type, false)
	if err2 != nil {
		return nil, &common.ErrorResponse{
			Code:    403,
			Message: "Login failed",
			Details: "Not enough permissions",
		}
	}

	user.UserCourses = courses

	loggedUser := dtos.LoggedUserDTO{}.From(user)

	accessToken := tokens.AccessToken{}
	accessTokenStr, _ := accessToken.New(loggedUser)
	refreshToken := tokens.RefreshToken{}
	refreshTokenStr, _ := refreshToken.New(loggedUser)

	c.SetCookie(
		"refresh_token",
		refreshTokenStr,
		int(initializers.GlobalAppConfig.REFRESH_LENGTH.Seconds()),
		"/",
		"",
		false,
		true,
	)
	return &AuthResponse{
		AccessToken: accessTokenStr,
	}, nil
}
