package files

import (
	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/modules/files/handlers"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(app *app.App, rg *gin.RouterGroup) {
	rg.POST("courses/:courseId/files", app.WithUserDataRoleWithoutCourse(handlers.FileUpload))
}

func RegisterRoutesUnauth(app *app.App, rg *gin.RouterGroup) {
	rg.GET("courses/:courseId/files/:fileId", app.WithoutAuth(handlers.FileServe))
}
