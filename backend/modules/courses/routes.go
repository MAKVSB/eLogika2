package courses

import (
	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/modules/courses/handlers"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(app *app.App, rg *gin.RouterGroup) {
	rg.POST("courses", app.WithUserDataRoleWithoutCourse(handlers.CourseInsert))
	rg.PUT("courses/:courseId", app.WithUserDataRole(handlers.Update))
	rg.DELETE("courses/:courseId", app.WithUserDataRole(handlers.Delete))
	rg.POST("courses/:courseId/duplicate", app.WithUserDataRole(handlers.CourseDuplicate))
	rg.GET("courses", app.WithUserDataRoleWithoutCourse(handlers.List))
	rg.GET("courses/user", app.WithUserData(handlers.ListUserCourses))
	rg.GET("courses/:courseId", app.WithUserDataRole(handlers.CourseGetByID))

	rg.GET("courses/:courseId/attendance", app.WithUserDataRole(handlers.ListAttendance))

	rg.GET("courses/:courseId/users", app.WithUserDataRole(handlers.ListCourseUsers))
	rg.POST("courses/:courseId/users", app.WithUserDataRole(handlers.AddCourseUser))
	rg.DELETE("courses/:courseId/users", app.WithUserDataRole(handlers.RemoveCourseUser))
}
