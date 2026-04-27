package users

import (
	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/modules/users/handlers"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(app *app.App, rg *gin.RouterGroup) {
	rg.GET("users", app.WithUserData(handlers.List))
	rg.POST("users", app.WithUserData(handlers.UserInsert))

	rg.GET("users/self", app.WithUserData(handlers.GetByID))
	rg.GET("users/:userId", app.WithUserData(handlers.GetByID))

	rg.PUT("users/self", app.WithUserData(handlers.UserUpdate))
	rg.PUT("users/:userId", app.WithUserData(handlers.UserUpdate))

	rg.PUT("users/self/password", app.WithUserData(handlers.ChangePass))
	rg.PUT("users/:userId/password", app.WithUserData(handlers.ChangePass))

	rg.POST("users/self/tokens", app.WithUserData(handlers.TokenCreate))
	rg.DELETE("users/self/tokens/:tokenId", app.WithUserData(handlers.TokenRevoke))
	// rg.GET("users/notifications", wrappers.WithUserDataRole(handlers.GetSelf))
	// rg.POST("users/notifications/", wrappers.WithUserDataRole(handlers.GetSelf))
	// rg.POST("users/notifications/:notificationId", wrappers.WithUserDataRole(handlers.GetSelf))
}
