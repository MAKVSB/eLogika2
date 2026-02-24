package handlers

import (
	"os"

	"elogika.vsb.cz/backend/auth"
	"elogika.vsb.cz/backend/initializers"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/modules/print/helpers"
	"elogika.vsb.cz/backend/services"
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// @Summary Print joined students
// @Tags Print
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param courseId path int true "ID of the corresponding course"
// @Param termId path int false "ID of the corresponding course"
// @Success 200 {file} file "PDF file of joined students"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 422 {object} common.ErrorResponse "Data validation errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/courses/{courseId}/print/term/{termId} [post]
func PrintTermJoined(c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, params, _ := utils.GetRequestData[
		struct {
			CourseID uint `uri:"courseId" binding:"required"`
			TermID   uint `uri:"termId"`
		},
		any,
	](c)
	if err != nil {
		return err
	}

	// TODO validate from here

	// Check role validity
	if err := auth.GetClaimCourseRole(userData, params.CourseID, userRole); err != nil {
		return err
	}

	termService := services.TermService{}

	modifier := func(db *gorm.DB) *gorm.DB {
		return db.Preload("Term").Preload("Term.Course").Preload("Term.CourseItem").Order("\"User\".\"family_name\"")
	}

	joinedStudents, _, err := termService.ListJoinedStudents(
		initializers.DB,
		params.TermID,
		userData.ID,
		userRole,
		&modifier,
		false,
		nil,
		false,
		false,
		false,
	)
	if err != nil {
		return err
	}

	workDir, err2 := os.Getwd()
	if err2 != nil {
		return &common.ErrorResponse{
			Code:    500,
			Message: "Failed to print questions",
			Details: err2.Error(),
		}
	}

	tmpFolder, err2 := utils.CreateTmpFolder(workDir)
	if err2 != nil {
		return &common.ErrorResponse{
			Code:    500,
			Message: "Failed to print questions",
			Details: err2.Error(),
		}
	}

	testOutputDir, err2 := utils.CreateFolder(tmpFolder)
	if err2 != nil {
		return &common.ErrorResponse{
			Code:    500,
			Message: "Failed to print questions",
			Details: err2.Error(),
		}
	}

	filepath, err2 := helpers.PrintTermJoined(joinedStudents, workDir, testOutputDir)
	if err2 != nil {
		return &common.ErrorResponse{
			Code:    500,
			Message: "Failed to print questions",
			Details: err2.Error(),
		}
	}
	c.FileAttachment(filepath, uuid.NewString())

	return nil
}
