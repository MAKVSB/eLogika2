package activities

import (
	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/modules/activities/handlers"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(app *app.App, rg *gin.RouterGroup) {
	rg.GET("courses/:courseId/activities/:courseItemId", app.WithUserDataRole(handlers.List))
	rg.GET("courses/:courseId/activities/:courseItemId/:termId", app.WithUserDataRole(handlers.List))

	rg.GET("courses/:courseId/activities/available", app.WithUserDataRole(handlers.ListAvailable))
	rg.PUT("courses/:courseId/activities/prepare", app.WithUserDataRole(handlers.ActivityInstancePrepare))
	rg.GET("courses/:courseId/activities/instance/:courseItemId/:instanceId", app.WithUserDataRole(handlers.ActivityInstanceGet))
	rg.PUT("courses/:courseId/activities/instance/:instanceId", app.WithUserDataRole(handlers.ActivityInstanceSave))
	rg.DELETE("courses/:courseId/activities/instance/:instanceId", app.WithUserDataRole(handlers.ActivityInstanceDelete))
}
