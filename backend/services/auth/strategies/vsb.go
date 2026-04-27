package auth_strategies

import (
	"net/url"
	"strings"

	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"github.com/gin-gonic/gin"
	"gopkg.in/cas.v2"
)

type AuthStrategyVsb struct {
}

func (AuthStrategyVsb) Authenticate(app *app.App, c *gin.Context, authData *AuthRequest) (*AuthResponse, *common.ErrorResponse) {
	if authData.Ticket == "" {
		params := url.Values{}
		params.Add("service", "https://elogika.vsb.cz/new/login/callback?provider=VSBCAS")

		return &AuthResponse{
			RedirectUrl: "https://www.sso.vsb.cz/login?" + params.Encode(),
		}, nil
	} else {
		casUrl, err := url.Parse("https://www.sso.vsb.cz/")
		if err != nil {
			return nil, &common.ErrorResponse{
				Code:    500,
				Message: "Login failed",
				Details: "Failed to parse VSB-SSO url",
			}
		}

		var serviceUrl *url.URL
		serviceUrl, err = url.Parse("https://elogika.vsb.cz/new/login/callback?provider=VSBCAS")
		if err != nil {
			return nil, &common.ErrorResponse{
				Code:    500,
				Message: "Login failed",
				Details: "Failed to parse VSB-SSO url",
			}
		}

		casRestClient := cas.NewRestClient(&cas.RestOptions{
			CasURL:     casUrl,
			ServiceURL: serviceUrl,
		})

		test1, err := casRestClient.ValidateServiceTicket(cas.ServiceTicket(authData.Ticket))
		if err != nil {
			return nil, &common.ErrorResponse{
				Code:    500,
				Message: "Login failed",
				Details: "Network error during validation",
			}
		}

		username := test1.User
		personId := test1.Attributes.Get("personId")
		if username == "" || personId == "" {
			return nil, &common.ErrorResponse{
				Code:    500,
				Message: "Login failed",
				Details: "Token is missing required data",
			}
		}

		var user *models.User
		if err := initializers.DB.
			Where("username = ?", strings.ToUpper(username)).
			Where("identity_provider = ?", enums.IdentityProviderVSB).
			Where("identity_provider_id = ?", personId).
			First(&user).Error; err != nil {
			return nil, &common.ErrorResponse{
				Code:    401,
				Message: "Login failed",
				Details: "Invalid credentials",
			}
		}

		return AuthenticateCommon(app, c, user)
	}
}
