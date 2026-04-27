package categories

import (
	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/modules/categories/handlers"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(app *app.App, rg *gin.RouterGroup) {
	rg.GET("courses/:courseId/chapters/:chapterId/categories", app.WithUserDataRole(handlers.List))

	rg.POST("courses/:courseId/categories", app.WithUserDataRole(handlers.Insert))
	rg.PUT("courses/:courseId/categories/:categoryId", app.WithUserDataRole(handlers.Update))
	rg.GET("courses/:courseId/categories/:categoryId", app.WithUserDataRole(handlers.GetByID))
	rg.GET("courses/:courseId/categories", app.WithUserDataRole(handlers.List))
}
