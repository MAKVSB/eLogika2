package handlers

import (
	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/auth/tokens"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/modules/courses/dtos"
	"elogika.vsb.cz/backend/utils"
	"elogika.vsb.cz/backend/utils/tiptap"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// @Description Request to insert new course
type CourseInsertRequest struct {
	Name          string                     `json:"name" binding:"required" validate:"min=1,max=100"`     // Name of the course
	Content       *models.TipTapContent      `json:"content" binding:"required" ts_type:"JSONContent"`     // Course text in json (Using TipTap editor format)
	Shortname     string                     `json:"shortname" binding:"required" validate:"min=1,max=20"` // Short name fort course
	Public        bool                       `json:"public"`                                               // Can any user join ?
	Year          uint                       `json:"year" binding:"required"`                              // Start year of academic year
	Semester      enums.SemesterEnum         `json:"semester" binding:"required"`                          // Semester of the above year
	PointsMin     float64                    `json:"pointsMin"`                                            // Minimum required points to pass
	PointsMax     float64                    `json:"pointsMax"`                                            // Maximum points
	ImportOptions models.CourseImportOptions `json:"importOptions" binding:"required"`

	AttendanceRequirements models.CourseAttendanceRequirements `json:"attendanceRequirements"`
}

// @Description Newly created course
type CourseInsertResponse struct {
	Data dtos.CourseDTO `json:"data"`
}

// @Summary Create new course
// @Tags Courses
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param body body CourseInsertRequest true "New data for course"
// @Success 200 {object} CourseInsertResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 422 {object} common.ErrorResponse "Data validation errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/courses/ [post]
func CourseInsert(app *app.App, c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, _, reqData := utils.GetRequestData[
		any,
		CourseInsertRequest,
	](c)
	if err != nil {
		return err
	}

	// TODO validate from here

	// Check role
	if userRole != enums.CourseUserRoleAdmin {
		return &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
			Details: "Code: 45",
		}
	}

	// Resolve the import provider and the IDs matching the import code. There is no course
	// yet to resolve a tenant from, so this always uses the default provider.
	provider, err := app.ImportFactory.Default()
	if err != nil {
		return err
	}
	importOptions, err := provider.ResolveCourseImportOptions(reqData.ImportOptions)
	if err != nil {
		return err
	}

	course := &models.Course{
		ID:            0,
		Version:       1,
		Name:          reqData.Name,
		Content:       reqData.Content,
		Shortname:     reqData.Shortname,
		Public:        reqData.Public,
		Year:          reqData.Year,
		Semester:      reqData.Semester,
		PointsMin:     reqData.PointsMin,
		PointsMax:     reqData.PointsMax,
		ImportOptions: importOptions,

		AttendanceRequirements: reqData.AttendanceRequirements,
	}

	if err := utils.Transaction(initializers.DB, func(tx *gorm.DB) error {
		err = tiptap.FindAndSaveRelations(tx, userData.ID, reqData.Content, &course, "ContentFiles")
		if err != nil {
			return err
		}

		if err := tx.Save(&course).Error; err != nil {
			return &common.ErrorResponse{
				Code:    500,
				Message: "Failed to insert course",
			}
		}

		chapter := &models.Chapter{
			ID:       0,
			Version:  1,
			CourseID: course.ID,
			Name:     reqData.Name,
			Content:  reqData.Content,
			Visible:  false,
			Order:    1,
		}

		err = tiptap.FindAndSaveRelations(tx, userData.ID, reqData.Content, &chapter, "ContentFiles")
		if err != nil {
			return err
		}

		if err := tx.Save(&chapter).Error; err != nil {
			return &common.ErrorResponse{
				Code:    500,
				Message: "Failed to insert chapter",
			}
		}

		// Link back the chapter ID
		course.ChapterID = &chapter.ID
		if err := tx.Save(&course).Error; err != nil {
			return &common.ErrorResponse{
				Code:    500,
				Message: "Failed to insert course",
			}
		}

		return nil
	}); err != nil {
		return err
	}

	course, err = app.CourseSrv.GetCourseByID(initializers.DB, course.ID, userData.ID, userRole, nil, true, nil)
	if err != nil {
		return err
	}

	filesToken, err := utils.GetFilesToken(c, userData.ID, course.ContentFiles)
	if err != nil {
		return err
	}

	at := tokens.AccessToken{}
	at.TokenType = enums.JWTTokenTypeAccess
	at.UserID = userData.ID
	at.InvalidateByUser()

	c.JSON(200, CourseInsertResponse{
		Data: dtos.CourseDTO{}.From(course, filesToken),
	})
	return nil
}
