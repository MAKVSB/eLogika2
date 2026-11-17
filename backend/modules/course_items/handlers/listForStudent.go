package handlers

import (
	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/modules/course_items/dtos"
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
)

type StudentCourseItemListResponse struct {
	Items       []dtos.StudentCourseItemDTO       `json:"items"`
	TotalPoints float64                           `json:"totalPoints"`
	TotalMin    float64                           `json:"totalMin"`
	TotalMax    float64                           `json:"totalMax"`
	TotalPassed bool                              `json:"totalPassed"`
	Results     []dtos.StudentCourseItemResultDTO `json:"results"`
	Attendance  *dtos.StudentAttendanceDTO        `json:"attendance"`
}

// @Summary List all available course items in course
// @Tags CourseItems
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param courseId path int true "ID of the corresponding course"
// @Param body body QuestionListRequest true "Ability to filter results"
// @Success 200 {object} QuestionListResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/courses/{courseId}/items/students [get]
func ListForStudent(app *app.App, c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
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

	// If not student
	if userRole != enums.CourseUserRoleStudent {
		return &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
			Details: "Code: 38",
		}
	}

	// TODO validate from here

	var course *models.Course
	if err := initializers.DB.
		First(&course, params.CourseID).Error; err != nil {
		return &common.ErrorResponse{
			Code:    500,
			Message: "Failed to fetch course data",
			Details: err.Error(),
		}
	}

	var results []*models.CourseItemResult
	if err := initializers.DB.
		Where("student_id = ?", userData.ID).
		InnerJoins("Term").
		InnerJoins("CourseItem", initializers.DB.Where("CourseItem.course_id = ?", params.CourseID)).
		Preload("CourseItem.TestDetail").
		Preload("CourseItem.Parent").
		Preload("TestInstance").
		Preload("ActivityInstance").
		Preload("UpdatedBy").
		Order("course_item_results.course_item_id, Term.active_from, course_item_results.created_at DESC").
		Find(&results).Error; err != nil {
		return &common.ErrorResponse{
			Code:    500,
			Message: "Failed to fetch student results",
			Details: err.Error(),
		}
	}

	for _, res := range results {
		if res.CourseItem.Type == enums.CourseItemTypeTest {
			if res.TestInstance.State != enums.TestInstanceStateFinished {
				res.Points = 0
				res.Final = false
			}
		}
	}

	var courseUser *models.CourseUser
	if err := initializers.DB.
		Select("StudyForm").
		Where("course_id = ?", params.CourseID).
		Where("user_id = ?", userData.ID).
		First(&courseUser).Error; err != nil {
		return &common.ErrorResponse{
			Code:    500,
			Message: "Failed to fetch user data",
			Details: err.Error(),
		}
	}

	resultTree, err := app.CourseItemSrv.ViewResults(initializers.DB, params.CourseID, userData.ID, nil, userData.ID, userRole)
	if err != nil {
		return err
	}

	totalPoints := resultTree.Points
	totalPassed := resultTree.RequirementsMet
	dtoList := make([]dtos.StudentCourseItemDTO, len(resultTree.Children))
	for i, ci := range resultTree.Children {
		dtoList[i] = dtos.StudentCourseItemDTO{}.From2(ci)
	}

	dtoList2 := make([]dtos.StudentCourseItemResultDTO, len(results))
	for i, res := range results {
		dtoList2[i] = dtos.StudentCourseItemResultDTO{}.From(res)
	}

	var attendanceDTO *dtos.StudentAttendanceDTO
	if course.ImportOptions.SubjectVersionID != nil && course.ImportOptions.SemesterID != nil {
		if provider, err := app.ImportFactory.ForCourse(course.ID); err == nil {
			if attendance, err := provider.GetAttendance(
				userData.Username,
				*course.ImportOptions.SubjectVersionID,
				*course.ImportOptions.SemesterID,
				course.ImportOptions.Date,
			); err == nil {
				required := course.AttendanceRequirements.Fulltime
				if courseUser.StudyForm != nil && *courseUser.StudyForm == enums.StudyFormCombined {
					required = course.AttendanceRequirements.Combined
				}

				dto := dtos.StudentAttendanceDTO{}.From(attendance, required)
				attendanceDTO = &dto
			}
		}
	}

	c.JSON(200, StudentCourseItemListResponse{
		Items:       dtoList,
		Results:     dtoList2,
		TotalPoints: totalPoints,
		TotalMin:    course.PointsMin,
		TotalMax:    course.PointsMax,
		TotalPassed: totalPassed,
		Attendance:  attendanceDTO,
	})

	return nil
}
