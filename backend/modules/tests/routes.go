package tests

import (
	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/modules/auth/wrappers"
	"elogika.vsb.cz/backend/modules/tests/handlers"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(app *app.App, rg *gin.RouterGroup) {
	rg.GET("courses/:courseId/tests/:courseItemId", app.WithUserDataRole(handlers.List))
	rg.GET("courses/:courseId/tests/:courseItemId/:termId", app.WithUserDataRole(handlers.List))
	rg.POST("courses/:courseId/tests/:courseItemId/:termId/generate", app.WithUserDataRole(handlers.Generate))
	rg.GET("courses/:courseId/tests/:courseItemId/instances/:testId", app.WithUserDataRole(handlers.ListInstance))
	rg.DELETE("courses/:courseId/tests/:courseItemId/instances/:testId", app.WithUserDataRole(handlers.TestDelete))
	rg.POST("courses/:courseId/tests/:courseItemId/instances/:testId/create", app.WithUserDataRole(handlers.CreateInstance))

	rg.PUT("courses/:courseId/tests/:courseItemId/instance/:instanceId/tutorsave", app.WithUserDataRole(handlers.TestInstanceTutorSave))
	rg.GET("courses/:courseId/tests/:courseItemId/instance/:instanceId", app.WithUserDataRole(handlers.TestInstanceTutorGet))
	rg.GET("courses/:courseId/tests/:courseItemId/instance/:instanceId/telemetry", app.WithUserDataRole(handlers.TestInstanceGetTelemetry))
	rg.GET("courses/:courseId/tests/:courseItemId/instance/:instanceId/rrweb/:sessionToken", app.WithUserDataRole(handlers.TestInstanceGetRRWEB))
	rg.DELETE("courses/:courseId/tests/:courseItemId/instance/:instanceId", app.WithUserDataRole(handlers.TestInstanceDelete))

	rg.GET("courses/:courseId/tests/available", app.WithUserDataRole(handlers.ListAvailable))
	rg.POST("courses/:courseId/tests/prepare", app.WithUserDataRole(handlers.TestInstancePrepare))
	rg.POST("courses/:courseId/tests/evaluate", app.WithUserDataRole(handlers.TestEvaluate))

	rg.GET("tests/:instanceId", wrappers.WithUserDataRole(handlers.TestInstanceGet))
	rg.PUT("tests/:instanceId/start", wrappers.WithUserDataRole(handlers.TestInstanceStart))
	rg.PUT("tests/:instanceId/save", wrappers.WithUserDataRole(handlers.TestInstanceSave))
	rg.PUT("tests/:instanceId/finish", wrappers.WithUserDataRole(handlers.TestInstanceFinish))
	rg.POST("tests/:instanceId/telemetry", wrappers.WithUserDataRole(handlers.TestInstanceTelemetry))
	rg.POST("tests/:instanceId/rrweb", wrappers.WithUserDataRole(handlers.TestInstanceRRWEB))
	rg.POST("tests/:instanceId/recognizererror", app.WithUserDataRoleWithoutCourse(handlers.RecognizerReport))
}
