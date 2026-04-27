package print

import (
	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/modules/print/handlers"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(app *app.App, rg *gin.RouterGroup) {
	rg.POST("courses/:courseId/print/tests", app.WithUserDataRole(handlers.PrintTest))
	rg.POST("courses/:courseId/print/questions", app.WithUserDataRole(handlers.PrintQuestion))
	rg.POST("courses/:courseId/print/questions/:questionId", app.WithUserDataRole(handlers.PrintQuestion))
	rg.POST("courses/:courseId/print/term/:termId", app.WithUserDataRole(handlers.PrintTermJoined))
}
