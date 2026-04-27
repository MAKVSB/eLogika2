package export

import (
	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/modules/export/handlers"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(app *app.App, rg *gin.RouterGroup) {
	rg.POST("courses/:courseId/export/grades", app.WithUserDataRole(handlers.ExportGrades))
	rg.POST("courses/:courseId/export/term", app.WithUserDataRole(handlers.ExportTermGrades))
}
