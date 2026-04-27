package course_item_terms

import (
	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/modules/course_item_terms/handlers"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(app *app.App, rg *gin.RouterGroup) {
	rg.POST("courses/:courseId/items/:courseItemId/terms", app.WithUserDataRole(handlers.Insert))
	rg.PUT("courses/:courseId/items/:courseItemId/terms/:termId", app.WithUserDataRole(handlers.Update))
	rg.DELETE("courses/:courseId/items/:courseItemId/terms/:termId", app.WithUserDataRole(handlers.Delete))
	rg.GET("courses/:courseId/items/:courseItemId/terms", app.WithUserDataRole(handlers.ListByItem))
	rg.GET("courses/:courseId/items/:courseItemId/terms/recursive", app.WithUserDataRole(handlers.ListByItemRecursive))
	rg.GET("courses/:courseId/items/:courseItemId/terms/:termId", app.WithUserDataRole(handlers.GetByID))

	rg.GET("courses/:courseId/items/:courseItemId/terms/:termId/students", app.WithUserDataRole(handlers.ListJoinedStudents))
	rg.POST("courses/:courseId/items/:courseItemId/terms/:termId/students", app.WithUserDataRole(handlers.UserJoin))
	rg.DELETE("courses/:courseId/items/:courseItemId/terms/:termId/students", app.WithUserDataRole(handlers.UserLeave))
	rg.DELETE("courses/:courseId/items/:courseItemId/terms/:termId/students/multi", app.WithUserDataRole(handlers.UserLeaveMulti))

	rg.GET("courses/:courseId/terms", app.WithUserDataRole(handlers.ListForStudent))
}
