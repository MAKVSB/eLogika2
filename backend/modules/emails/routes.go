package emails

import (
	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/modules/emails/handlers"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(app *app.App, rg *gin.RouterGroup) {
	rg.POST("emails", app.WithUserDataRoleWithoutCourse(handlers.EmailInsert))
	rg.POST("emails/:courseId", app.WithUserDataRoleWithoutCourse(handlers.EmailInsert))
	rg.PUT("emails/:courseId/:emailId", app.WithUserDataRoleWithoutCourse(handlers.EmailUpdate))
	rg.POST("emails/:courseId/:emailId/retry/:recipientId", app.WithUserDataRoleWithoutCourse(handlers.EmailRetry))
	rg.GET("emails/:courseId/:emailId", app.WithUserDataRoleWithoutCourse(handlers.EmailGetByID))
	rg.GET("emails/:courseId/creator", app.WithUserDataRoleWithoutCourse(handlers.Creator))
	rg.POST("emails/:courseId/recipients", app.WithUserDataRoleWithoutCourse(handlers.GetRecipients))
	rg.GET("emails/:courseId", app.WithUserDataRoleWithoutCourse(handlers.List))
}
