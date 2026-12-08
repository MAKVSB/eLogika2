package handlers

import (
	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	courseItemDtos "elogika.vsb.cz/backend/modules/course_items/dtos"
	"elogika.vsb.cz/backend/modules/courses/dtos"
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
)

// @Description Attendance of the students taught by the current user
type CourseAttendanceListResponse struct {
	Data []dtos.CourseStudentAttendanceDTO `json:"data"`
}

// @Summary List attendance of taught students
// @Description Students whose attendance couldn't be loaded are left out of the list. Courses
// @Description not linked to a subject version and semester return an empty list.
// @Tags Courses
// @Security ApiKeyAuth
// @Produce  json
// @Param courseId path int true "ID of the corresponding course"
// @Success 200 {object} CourseAttendanceListResponse "Successful operation"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/courses/{courseId}/attendance [get]
func ListAttendance(app *app.App, c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, params, _ := utils.GetRequestData[
		struct {
			CourseID uint `uri:"courseId" binding:"required"`
		},
		any,
	](c)
	if err != nil {
		return err
	}

	if userRole != enums.CourseUserRoleTutor && userRole != enums.CourseUserRoleAdmin && userRole != enums.CourseUserRoleGarant {
		return &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
			Details: "Code: 119",
		}
	}

	var course *models.Course
	if err := initializers.DB.First(&course, params.CourseID).Error; err != nil {
		return &common.ErrorResponse{
			Code:    500,
			Message: "Failed to fetch course data",
			Details: err.Error(),
		}
	}

	response := CourseAttendanceListResponse{Data: []dtos.CourseStudentAttendanceDTO{}}

	subjectVersionID, semesterID := course.ImportOptions.SubjectVersionID, course.ImportOptions.SemesterID
	if subjectVersionID == nil || semesterID == nil {
		c.JSON(200, response)
		return nil
	}

	students, err := app.CourseSrv.GetTeachedStudents(initializers.DB, params.CourseID, userData.ID, userRole, nil)
	if err != nil {
		return err
	}
	if len(students) == 0 {
		c.JSON(200, response)
		return nil
	}

	studentIDs := make([]uint, len(students))
	logins := make([]string, len(students))
	for i, s := range students {
		studentIDs[i] = s.ID
		logins[i] = s.Username
	}

	var courseUsers []*models.CourseUser
	if err := initializers.DB.
		Select("UserID", "StudyForm").
		Where("course_id = ?", params.CourseID).
		Where("user_id IN ?", studentIDs).
		Find(&courseUsers).Error; err != nil {
		return &common.ErrorResponse{
			Code:    500,
			Message: "Failed to fetch user data",
			Details: err.Error(),
		}
	}

	studyForms := make(map[uint]*enums.StudyFormEnum, len(courseUsers))
	for _, cu := range courseUsers {
		studyForms[cu.UserID] = cu.StudyForm
	}

	provider, err := app.ImportFactory.ForCourse(course.ID)
	if err != nil {
		return err
	}

	attendances, err := provider.GetAttendanceBatch(logins, *subjectVersionID, *semesterID)
	if err != nil {
		return err
	}

	for _, s := range students {
		attendance, ok := attendances[s.Username]
		if !ok {
			continue
		}

		required := course.AttendanceRequirements.ForStudyForm(studyForms[s.ID])
		response.Data = append(response.Data, dtos.CourseStudentAttendanceDTO{
			UserID:     s.ID,
			Attendance: courseItemDtos.StudentAttendanceDTO{}.From(attendance, required),
		})
	}

	c.JSON(200, response)

	return nil
}
