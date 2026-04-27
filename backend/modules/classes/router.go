package classes

import (
	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/modules/classes/handlers"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(app *app.App, rg *gin.RouterGroup) {
	rg.GET("courses/:courseId/classes", app.WithUserDataRole(handlers.List))
	rg.POST("courses/:courseId/classes/import", app.WithUserDataRole(handlers.ImportClasses))
	rg.POST("courses/:courseId/classes", app.WithUserDataRole(handlers.ClassInsert))
	rg.PUT("courses/:courseId/classes/:classId", app.WithUserDataRole(handlers.ClassUpdate))
	rg.GET("courses/:courseId/classes/:classId", app.WithUserDataRole(handlers.ClassGetByID))
	rg.DELETE("courses/:courseId/classes/:classId", app.WithUserDataRole(handlers.ClassDelete))

	rg.GET("courses/:courseId/classes/:classId/students", app.WithUserDataRole(handlers.ListStudents))
	rg.POST("courses/:courseId/classes/:classId/students/import", app.WithUserDataRole(handlers.ImportStudents))
	rg.POST("courses/:courseId/classes/:classId/students", app.WithUserDataRole(handlers.AddStudent))
	rg.DELETE("courses/:courseId/classes/:classId/students", app.WithUserDataRole(handlers.RemoveStudent))

	rg.GET("courses/:courseId/classes/:classId/tutors", app.WithUserDataRole(handlers.ListTutors))
	rg.POST("courses/:courseId/classes/:classId/tutors", app.WithUserDataRole(handlers.AddTutor))
	rg.DELETE("courses/:courseId/classes/:classId/tutors", app.WithUserDataRole(handlers.RemoveTutor))
}
