package course_items

import (
	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/modules/course_items/handlers"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(app *app.App, rg *gin.RouterGroup) {
	rg.POST("courses/:courseId/items", app.WithUserDataRole(handlers.Insert))
	rg.PUT("courses/:courseId/items/:courseItemId", app.WithUserDataRole(handlers.Update))
	rg.DELETE("courses/:courseId/items/:courseItemId", app.WithUserDataRole(handlers.Delete))

	rg.GET("courses/:courseId/items", app.WithUserDataRole(handlers.List))
	rg.GET("courses/:courseId/items/students", app.WithUserDataRole(handlers.ListForStudent))
	rg.GET("courses/:courseId/items/:courseItemId", app.WithUserDataRole(handlers.GetByID))

	rg.GET("courses/:courseId/items/:courseItemId/results", app.WithUserDataRole(handlers.ListResults))
	rg.PUT("courses/:courseId/items/:courseItemId/results/:resultId", app.WithUserDataRole(handlers.SelectResult))
}
