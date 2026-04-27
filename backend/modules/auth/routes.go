package auth

import (
	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/modules/auth/handlers"
	"elogika.vsb.cz/backend/modules/auth/wrappers"
	"github.com/gin-gonic/gin"
)

func RegisterRoutesUnauth(app *app.App, rg *gin.RouterGroup) {
	rg.POST("auth/login", app.WithoutAuth(handlers.Login))
	rg.POST("auth/refresh", app.WithoutAuth(handlers.Refresh))
}

func RegisterRoutes(app *app.App, rg *gin.RouterGroup) {
	rg.POST("auth/logout", wrappers.WithToken(handlers.Logout))
	rg.POST("auth/logout/all", wrappers.WithToken(handlers.LogoutAll))
	rg.PUT("auth/pushtoken", app.WithUserData(handlers.PushTokenPut))
	rg.DELETE("auth/pushtoken", app.WithUserData(handlers.PushTokenDelete))
}
