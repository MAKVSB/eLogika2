package emails

import (
	"elogika.vsb.cz/backend/modules/auth/wrappers"
	"elogika.vsb.cz/backend/modules/emails/handlers"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(rg *gin.RouterGroup) {
	rg.POST("emails", wrappers.WithUserDataRole(handlers.EmailInsert))
	rg.POST("emails/:courseId", wrappers.WithUserDataRole(handlers.EmailInsert))
	rg.PUT("emails/:courseId/:emailId", wrappers.WithUserDataRole(handlers.EmailUpdate))
	rg.POST("emails/:courseId/:emailId/retry/:recipientId", wrappers.WithUserDataRole(handlers.EmailRetry))
	rg.GET("emails/:courseId/:emailId", wrappers.WithUserDataRole(handlers.EmailGetByID))
	rg.GET("emails/:courseId/creator", wrappers.WithUserDataRole(handlers.Creator))
	rg.POST("emails/:courseId/recipients", wrappers.WithUserDataRole(handlers.GetRecipients))
	rg.GET("emails/:courseId", wrappers.WithUserDataRole(handlers.List))
}
