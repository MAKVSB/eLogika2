package support

import (
	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/modules/support/handlers"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(app *app.App, rg *gin.RouterGroup) {
	rg.POST("support", app.WithUserDataRoleWithoutCourse(handlers.SupportTicketInsert))
	rg.PUT("support/:ticketId", app.WithUserDataRoleWithoutCourse(handlers.SupportTicketUpdate))
	rg.DELETE("support/:ticketId", app.WithUserDataRoleWithoutCourse(handlers.SupportTicketDelete))
	rg.PUT("support/:ticketId/comment", app.WithUserDataRoleWithoutCourse(handlers.SupportTicketCommentInsert))
	rg.GET("support/:ticketId", app.WithUserDataRoleWithoutCourse(handlers.SupportTicketGetByID))
	rg.GET("support", app.WithUserDataRoleWithoutCourse(handlers.List))
}
