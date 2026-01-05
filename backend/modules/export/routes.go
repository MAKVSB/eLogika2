package export

import (
	"elogika.vsb.cz/backend/modules/auth/wrappers"
	"elogika.vsb.cz/backend/modules/export/handlers"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(rg *gin.RouterGroup) {
	rg.POST("courses/:courseId/export/grades", wrappers.WithUserDataRole(handlers.ExportGrades))
	rg.POST("courses/:courseId/export/term", wrappers.WithUserDataRole(handlers.ExportTermGrades))
}
