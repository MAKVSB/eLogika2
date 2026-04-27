package recognizer

import (
	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/modules/recognizer/handlers"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(app *app.App, rg *gin.RouterGroup) {
	rg.GET("recognizer/test/:identifier", app.WithUserDataRole(handlers.RecognizerTestGet))
	rg.POST("recognizer/test", app.WithUserDataRole(handlers.RecognizerTestSave))

}
