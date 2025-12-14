package autobonus

import (
	"elogika.vsb.cz/backend/modules/auth/wrappers"
	"elogika.vsb.cz/backend/modules/autobonus/handlers"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(rg *gin.RouterGroup) {
	rg.GET("courses/:courseId/autobonus", wrappers.WithUserDataRole(handlers.List))
	rg.PUT("courses/:courseId/autobonus", wrappers.WithUserDataRole(handlers.Update))

	rg.GET("courses/:courseId/autobonus/settings", wrappers.WithUserDataRole(handlers.GetCourseItems))
	rg.PUT("courses/:courseId/autobonus/settings", wrappers.WithUserDataRole(handlers.SetCourseItems))
}
