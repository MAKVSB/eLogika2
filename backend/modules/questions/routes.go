package questions

import (
	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/modules/questions/handlers"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(app *app.App, rg *gin.RouterGroup) {
	rg.GET("courses/:courseId/questions", app.WithUserDataRole(handlers.List))

	rg.POST("courses/:courseId/questions", app.WithUserDataRole(handlers.QuestionInsert))
	rg.PUT("courses/:courseId/questions/:questionId", app.WithUserDataRole(handlers.QuestionUpdate))
	rg.GET("courses/:courseId/questions/:questionId", app.WithUserDataRole(handlers.QuestionGetByID))
	rg.DELETE("courses/:courseId/questions/:questionId", app.WithUserDataRole(handlers.QuestionDelete))

	// Question checks
	rg.POST("courses/:courseId/questions/:questionId/check", app.WithUserDataRole(handlers.Check))
	rg.DELETE("courses/:courseId/questions/:questionId/check", app.WithUserDataRole(handlers.Uncheck))
	rg.PATCH("courses/:courseId/questions/:questionId/toggleActive", app.WithUserDataRole(handlers.QuestionToggleActive))

	// Version change
	rg.PATCH("courses/:courseId/questions/:questionId/selectversion", app.WithUserDataRole(handlers.SelectVersion))
}
