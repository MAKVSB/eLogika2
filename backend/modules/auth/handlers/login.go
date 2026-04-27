package handlers

import (
	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/modules/common"
	auth_strategies "elogika.vsb.cz/backend/services/auth/strategies"
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
)

// @Summary User login
// @Tags Auth
// @Accept  json
// @Produce  json
// @Param body body auth_strategies.AuthRequest true "Login request data"
// @Success 200 {object} auth_strategies.AuthResponse "Successful operation"
// @Failure 401 {object} common.ErrorResponse "Unauthorised"
// @Failure 422 {object} common.ErrorResponse "Data validation errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/auth/login [post]
func Login(app *app.App, c *gin.Context) *common.ErrorResponse {
	// Load request data
	err, _, reqData := utils.GetRequestData[
		any,
		auth_strategies.AuthRequest,
	](c)
	if err != nil {
		return err
	}

	authFactory := auth_strategies.AuthFactory{}
	authStrategy := authFactory.GetStrategy(reqData.IdentityProvider)
	res, err := authStrategy.Authenticate(app, c, reqData)
	if err != nil {
		return err
	}
	c.JSON(200, res)
	return nil
}
