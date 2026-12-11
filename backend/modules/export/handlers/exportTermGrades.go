package handlers

import (
	"fmt"
	"strings"
	"time"

	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type TermGradeExportRequest struct {
	CourseItemIDs []uint             `json:"courseItems"`
	SumUp         bool               `json:"sumUp"`
	RoundMode     enums.RoundingMode `json:"roundMode"`
	TermID        uint               `json:"termId"`
}

// @Summary Export student grades
// @Tags Export
// @Security ApiKeyAuth
// @Produce text/csv
// @Param courseId path int true "ID of the corresponding course"
// @Success 200 {string} string "CSV file"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/courses/{courseId}/export/term [post]
func ExportTermGrades(app *app.App, c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, params, reqData := utils.GetRequestData[
		struct {
			CourseID uint `uri:"courseId" binding:"required"`
		},
		TermGradeExportRequest,
	](c)
	if err != nil {
		return err
	}

	// TODO validate from here
	for _, courseItemID := range reqData.CourseItemIDs {
		courseItem, err := app.CourseItemSrv.GetCourseItemByID(initializers.DB, params.CourseID, courseItemID, userData.ID, userRole, nil, false, nil)
		if err != nil {
			return err
		}

		if !courseItem.IsManagable {
			return &common.ErrorResponse{
				Code:    401,
				Message: "Cannot access specified item",
			}
		}
	}

	// Check that the term belongs to the course and the user can manage it
	var term models.Term
	if dbErr := initializers.DB.
		Where("id = ?", reqData.TermID).
		Where("course_id = ?", params.CourseID).
		First(&term).Error; dbErr != nil {
		return &common.ErrorResponse{
			Code:    404,
			Message: "Term not found",
			Details: dbErr.Error(),
		}
	}
	if _, err := app.TermSrv.GetTermByID(initializers.DB, params.CourseID, term.CourseItemID, term.ID, userData.ID, userRole, nil, false, nil); err != nil {
		return err
	}

	// Export only students currently joined to the term
	modifier := func(db *gorm.DB) *gorm.DB {
		return db.
			Order("\"User\".family_name")
	}

	joinedStudents, _, err := app.TermSrv.ListJoinedStudents(initializers.DB, term.ID, userData.ID, userRole, &modifier, false, nil, false, false, false)
	if err != nil {
		return err
	}

	users := make([]*models.User, 0, len(joinedStudents))
	for _, joinedStudent := range joinedStudents {
		if joinedStudent.User != nil {
			users = append(users, joinedStudent.User)
		}
	}

	// TODO Předělat

	rows := make([]string, 0)

	// Convert to DTOs
	for _, u := range users {
		studentResults, err := app.CourseItemSrv.ViewResults(initializers.DB, params.CourseID, u.ID, nil, userData.ID, userRole)
		if err != nil {
			return err
		}

		pointsPerItem := studentResults.Flatten()
		stringParts := []string{u.Username}

		if reqData.SumUp {
			points := 0.0
			for _, courseItemID := range reqData.CourseItemIDs {
				val, ok := pointsPerItem[courseItemID]
				if ok {
					points += val.Points
				}
			}
			stringParts = append(stringParts, utils.FormatPoints(points, reqData.RoundMode, 2))
		} else {
			for _, courseItemID := range reqData.CourseItemIDs {
				val, ok := pointsPerItem[courseItemID]
				if ok {
					stringParts = append(stringParts, utils.FormatPoints(val.Points, reqData.RoundMode, 2))
				} else {
					stringParts = append(stringParts, utils.FormatPoints(0, reqData.RoundMode, 2))
				}
			}
		}
		rows = append(rows, strings.Join(stringParts, ";"))
	}

	filename := fmt.Sprintf("elogika_export_%s.csv", time.Now().Format("20060102_1504"))
	c.Writer.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))
	c.Data(200, "text/csv", []byte(strings.Join(rows, "\n")))
	return nil
}
