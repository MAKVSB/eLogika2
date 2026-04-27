package templates

import (
	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/modules/templates/handlers"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(app *app.App, rg *gin.RouterGroup) {
	rg.GET("courses/:courseId/templates", app.WithUserDataRole(handlers.List))
	rg.POST("courses/:courseId/templates", app.WithUserDataRole(handlers.Insert))

	rg.GET("courses/:courseId/templates/creator", app.WithUserDataRole(handlers.Creator))
	rg.POST("courses/:courseId/templates/preview", app.WithUserDataRole(handlers.Preview))
	rg.GET("courses/:courseId/templates/:templateId", app.WithUserDataRole(handlers.TemplateGetByID))
	rg.PUT("courses/:courseId/templates/:templateId", app.WithUserDataRole(handlers.Update))
	rg.DELETE("courses/:courseId/templates/:templateId", app.WithUserDataRole(handlers.TemplateDelete))
}
