package handlers

import (
	"fmt"
	"strings"
	"time"

	"elogika.vsb.cz/backend/auth"
	"elogika.vsb.cz/backend/initializers"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/repositories"
	"elogika.vsb.cz/backend/services"
	services_course_item "elogika.vsb.cz/backend/services/courseItem"
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
)

type GradeExportRequest struct {
	CourseItemIDs []uint             `json:"courseItems"`
	SumUp         bool               `json:"sumUp"`
	RoundMode     enums.RoundingMode `json:"roundMode"`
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
// @Router /api/v2/courses/{courseId}/export/grades [post]
func ExportGrades(c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, params, reqData := utils.GetRequestData[
		struct {
			CourseID uint `uri:"courseId" binding:"required"`
		},
		GradeExportRequest,
	](c)
	if err != nil {
		return err
	}

	// TODO validate from here

	// Check role validity
	if err := auth.GetClaimCourseRole(userData, params.CourseID, userRole); err != nil {
		return err
	}

	courseItemService := services_course_item.CourseItemService{}

	for _, courseItemID := range reqData.CourseItemIDs {
		courseItem, err := courseItemService.GetCourseItemByID(initializers.DB, params.CourseID, courseItemID, userData.ID, userRole, nil, false, nil)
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

	courseService := services.NewCourseService(repositories.NewCourseRepository())
	users, err := courseService.GetTeachedStudents(initializers.DB, params.CourseID, userData.ID, userRole, nil)
	if err != nil {
		return err
	}

	rows := make([]string, 0)

	// Convert to DTOs
	for _, u := range users {
		studentResults, err := courseItemService.ViewResultsTutor(initializers.DB, params.CourseID, u.ID, nil, userData.ID, userRole)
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
			stringParts = append(stringParts, utils.Float64ToString(points, reqData.RoundMode, 2))
		} else {
			for _, courseItemID := range reqData.CourseItemIDs {
				val, ok := pointsPerItem[courseItemID]
				if ok {
					stringParts = append(stringParts, utils.Float64ToString(val.Points, reqData.RoundMode, 2))
				} else {
					stringParts = append(stringParts, utils.Float64ToString(0, reqData.RoundMode, 2))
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
