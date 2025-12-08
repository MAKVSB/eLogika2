package announcements

import (
	"elogika.vsb.cz/backend/modules/announcements/handlers"
	"elogika.vsb.cz/backend/modules/auth/wrappers"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(rg *gin.RouterGroup) {
	rg.GET("courses/:courseId/announcements", wrappers.WithUserDataRole(handlers.List))

	rg.POST("courses/:courseId/announcements", wrappers.WithUserDataRole(handlers.AnnouncementInsert))
	rg.PUT("courses/:courseId/announcements/:announcementId", wrappers.WithUserDataRole(handlers.AnnouncementUpdate))
	rg.GET("courses/:courseId/announcements/:announcementId", wrappers.WithUserDataRole(handlers.AnnouncementGetByID))
	rg.DELETE("courses/:courseId/announcements/:announcementId", wrappers.WithUserDataRole(handlers.AnnouncementDelete))
}
