package chapters

import (
	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/modules/chapters/handlers"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(app *app.App, rg *gin.RouterGroup) {
	rg.POST("courses/:courseId/chapters/:parentId", app.WithUserDataRole(handlers.ChapterInsert))
	rg.PUT("courses/:courseId/chapters/:chapterId", app.WithUserDataRole(handlers.ChapterUpdate))
	rg.GET("courses/:courseId/chapters/:chapterId", app.WithUserDataRole(handlers.ChapterGetByID))
	rg.GET("courses/:courseId/chapters", app.WithUserDataRole(handlers.List))

	rg.PATCH("courses/:courseId/chapters/:chapterId/move/:direction", app.WithUserDataRole(handlers.ChapterMove))
}
