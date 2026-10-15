package handlers

import (
	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/initializers"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/auth/tokens"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// @Description Newly created course
type CourseDeleteResponse struct {
	Success bool `json:"success"`
}

// @Summary Delete course
// @Tags Courses
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param courseId path int true "ID of the course to be deleted"
// @Success 200 {object} CourseDeleteResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 422 {object} common.ErrorResponse "Data validation errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/courses/{courseId} [put]
func Delete(app *app.App, c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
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

	// TODO validate from here

	// If not admin
	if userRole != enums.CourseUserRoleAdmin {
		return &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
			Details: "Code: 42",
		}
	}

	if err := utils.Transaction(initializers.DB, func(tx *gorm.DB) error {
		course, err := app.CourseSrv.GetCourseByID(tx, params.CourseID, userData.ID, userRole, nil, true, nil)
		if err != nil {
			return err
		}

		tx.Delete(course)

		return nil
	}); err != nil {
		return err
	}

	at := tokens.AccessToken{}
	at.UserID = userData.ID
	at.TokenType = enums.JWTTokenTypeAccess
	at.InvalidateByUser()

	c.JSON(200, CourseDeleteResponse{
		Success: true,
	})

	return nil
}
