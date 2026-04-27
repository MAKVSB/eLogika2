package maintenance

import (
	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/modules/maintenance/handlers"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(app *app.App, rg *gin.RouterGroup) {
	rg.POST("maintenance/update", app.WithUserDataRoleWithoutCourse(handlers.Update))
}
