package auth_strategies

import (
	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"github.com/gin-gonic/gin"
)

type AuthStrategyInt struct {
}

func (AuthStrategyInt) Authenticate(app *app.App, c *gin.Context, authData *AuthRequest) (*AuthResponse, *common.ErrorResponse) {
	var user *models.User
	if err := initializers.DB.
		Where("email = ?", authData.Email).
		Where("identity_provider = ?", enums.IdentityProviderInternal).
		First(&user).Error; err != nil {
		return nil, &common.ErrorResponse{
			Code:    401,
			Message: "Login failed",
			Details: "Invalid credentials",
		}
	}

	if !app.UserSrv.CheckPasswordHash(authData.Password, user.Password) {
		return nil, &common.ErrorResponse{
			Code:    401,
			Message: "Login failed",
			Details: "Invalid credentials",
		}
	}

	return AuthenticateCommon(app, c, user)
}
