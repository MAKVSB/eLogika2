package autobonus

import (
	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/modules/autobonus/handlers"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(app *app.App, rg *gin.RouterGroup) {
	rg.GET("courses/:courseId/autobonus", app.WithUserDataRole(handlers.List))
	rg.PUT("courses/:courseId/autobonus", app.WithUserDataRole(handlers.Update))

	rg.GET("courses/:courseId/autobonus/settings", app.WithUserDataRole(handlers.GetCourseItems))
	rg.PUT("courses/:courseId/autobonus/settings", app.WithUserDataRole(handlers.SetCourseItems))
}
