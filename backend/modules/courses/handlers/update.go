package handlers

import (
	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/modules/courses/dtos"
	"elogika.vsb.cz/backend/utils"
	"elogika.vsb.cz/backend/utils/tiptap"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// @Description Request to insert new course
type CourseUpdateRequest struct {
	Name          string                     `json:"name" binding:"required" validate:"min=1,max=100"`     // Name of the course
	Content       *models.TipTapContent      `json:"content" binding:"required" ts_type:"JSONContent"`     // Course text in json (Using TipTap editor format)
	Shortname     string                     `json:"shortname" binding:"required" validate:"min=1,max=20"` // Short name fort course
	Public        bool                       `json:"public"`                                               // Can any user join ?
	Year          uint                       `json:"year" binding:"required"`                              // Start year of academic year
	Semester      enums.SemesterEnum         `json:"semester" binding:"required"`                          // Semester of the above year
	PointsMin     float64                    `json:"pointsMin"`                                            // Minimum required points to pass
	PointsMax     float64                    `json:"pointsMax"`                                            // Maximum points
	ImportOptions models.CourseImportOptions `json:"importOptions" binding:"required"`
	Version       uint                       `json:"version" binding:"required"` // Version signature to prevent concurrency problems

	AttendanceRequirements models.CourseAttendanceRequirements `json:"attendanceRequirements"`
}

// @Description Newly created course
type CourseUpdateResponse struct {
	Data dtos.CourseDTO `json:"data"`
}

// @Summary Modify course
// @Tags Courses
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param courseId path int true "ID of the updated course"
// @Param body body CourseUpdateRequest true "New data for course"
// @Success 200 {object} CourseUpdateResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 422 {object} common.ErrorResponse "Data validation errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/courses/{courseId} [put]
func Update(app *app.App, c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, params, reqData := utils.GetRequestData[
		struct {
			CourseID uint `uri:"courseId" binding:"required"`
		},
		CourseUpdateRequest,
	](c)
	if err != nil {
		return err
	}

	// TODO validate from here

	// If not admin, garant, or tutor
	if userRole != enums.CourseUserRoleAdmin && userRole != enums.CourseUserRoleGarant {
		return &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
			Details: "Code: 52",
		}
	}

	// Resolve the import provider and the IDs matching the import code
	provider, err := app.ImportFactory.ForCourse(params.CourseID)
	if err != nil {
		return err
	}
	importOptions, err := provider.ResolveCourseImportOptions(reqData.ImportOptions)
	if err != nil {
		return err
	}

	if err := utils.Transaction(initializers.DB, func(tx *gorm.DB) error {
		course, err := app.CourseSrv.GetCourseByID(tx, params.CourseID, userData.ID, userRole, nil, true, &reqData.Version)
		if err != nil {
			return err
		}

		// Update only selected values
		course.Version = reqData.Version + 1
		course.Name = reqData.Name
		err = tiptap.FindAndSaveRelations(tx, userData.ID, reqData.Content, &course, "ContentFiles")
		if err != nil {
			return err
		}
		course.Content = reqData.Content
		course.Shortname = reqData.Shortname
		course.Public = reqData.Public
		course.Year = reqData.Year
		course.PointsMin = reqData.PointsMin
		course.PointsMax = reqData.PointsMax
		course.Semester = reqData.Semester
		course.ImportOptions = importOptions
		course.AttendanceRequirements = reqData.AttendanceRequirements

		if err := tx.Save(&course).Error; err != nil {
			return &common.ErrorResponse{
				Code:    500,
				Message: "Failed to update course",
			}
		}

		return nil
	}); err != nil {
		return err
	}

	course, err := app.CourseSrv.GetCourseByID(initializers.DB, params.CourseID, userData.ID, userRole, nil, true, nil)
	if err != nil {
		return err
	}

	filesToken, err := utils.GetFilesToken(c, userData.ID, course.ContentFiles)
	if err != nil {
		return err
	}

	c.JSON(200, CourseUpdateResponse{
		Data: dtos.CourseDTO{}.From(course, filesToken),
	})

	return nil
}
