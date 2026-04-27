package announcements

import (
	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/modules/announcements/handlers"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(app *app.App, rg *gin.RouterGroup) {
	rg.GET("courses/:courseId/announcements", app.WithUserDataRoleWithoutCourse(handlers.List))

	rg.POST("courses/:courseId/announcements", app.WithUserDataRoleWithoutCourse(handlers.AnnouncementInsert))
	rg.PUT("courses/:courseId/announcements/:announcementId", app.WithUserDataRoleWithoutCourse(handlers.AnnouncementUpdate))
	rg.GET("courses/:courseId/announcements/:announcementId", app.WithUserDataRoleWithoutCourse(handlers.AnnouncementGetByID))
	rg.DELETE("courses/:courseId/announcements/:announcementId", app.WithUserDataRoleWithoutCourse(handlers.AnnouncementDelete))
}
