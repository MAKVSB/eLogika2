package handlers

import (
	"fmt"
	"strings"
	"time"

	"elogika.vsb.cz/backend/auth"
	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/modules/course_items/dtos"
	"elogika.vsb.cz/backend/repositories"
	"elogika.vsb.cz/backend/services"
	services_course_item "elogika.vsb.cz/backend/services/courseItem"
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
// @Router /api/v2/courses/{courseId}/export/grades [post]
func ExportTermGrades(c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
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

		if !courseItem.Editable {
			return &common.ErrorResponse{
				Code:    401,
				Message: "Cannot access specified item",
			}
		}
	}

	courseService := services.NewCourseService(repositories.NewCourseRepository())
	var users []*models.User

	termService := services.NewTermService(repositories.NewTermRepository())
	modifier := func(db *gorm.DB) *gorm.DB {
		return db.
			Order("\"User\".family_name")
	}
	joinedStudents, _, err := termService.ListJoinedStudents(initializers.DB, reqData.TermID, userData.ID, userRole, &modifier, false, nil, false, false)
	if err != nil {
		return err
	}

	for _, joinedStudent := range joinedStudents {
		// TODO validate if i should export only teached students ?
		// isTeached, userData, err := courseService.IsStudentTeached(initializers.DB, params.CourseID, userData.ID, userRole, nil, joinedStudent.UserID)
		// if err != nil {
		// 	return err
		// }
		// if isTeached {
		//	users = append(users, userData)
		// }
		users = append(users, joinedStudent.User)
	}

	// TODO Předělat

	var results []*models.CourseItemResult
	if err := initializers.DB.
		InnerJoins("Term").
		Preload("CourseItem").
		Preload("CourseItem.Parent").
		Preload("TestInstance").
		Preload("ActivityInstance").
		Where("term_id = ?", reqData.TermID).
		Find(&results).Error; err != nil {
		return &common.ErrorResponse{
			Code:    500,
			Message: "Failed to fetch student restuls",
			Details: err.Error(),
		}
	}

	for _, v := range results {
		v.Selected = true // temporary fix since there i only one instance of the test per term
	}

	childFilters := func(db *gorm.DB) *gorm.DB {
		return db.
			Joins("ActivityDetail").
			Joins("GroupDetail").
			Joins("TestDetail")
	}

	courseItemRepo := repositories.NewCourseItemRepository()
	rootCourseItems, err := courseItemRepo.LoadTreeCourse(initializers.DB, params.CourseID, nil, &childFilters)
	if err != nil {
		return err
	}

	rows := make([]string, 0)

	// Convert to DTOs
	for _, u := range users {
		pointsPerItem := make(map[uint]float64)
		var walk func(n *dtos.StudentCourseItemDTO)
		walk = func(n *dtos.StudentCourseItemDTO) {
			pointsPerItem[n.ID] = n.Points

			for _, c := range n.Childs {
				walk(c)
			}
		}

		for _, rootCourseItem := range rootCourseItems {
			courseItemPoints, _, _, _, _ := courseService.CalculateItemResult(rootCourseItem, u.ID, &results, true, false)
			walk(&courseItemPoints)
		}

		stringParts := []string{u.Username}

		if reqData.SumUp {
			points := 0.0
			for _, courseItemID := range reqData.CourseItemIDs {
				val, ok := pointsPerItem[courseItemID]
				if ok {
					points += val
				}
			}
			stringParts = append(stringParts, utils.Float64ToString(points, reqData.RoundMode, 2))
		} else {
			for _, courseItemID := range reqData.CourseItemIDs {
				val, ok := pointsPerItem[courseItemID]
				if !ok {
					val = 0
				}
				stringParts = append(stringParts, utils.Float64ToString(val, reqData.RoundMode, 2))
			}
		}
		rows = append(rows, strings.Join(stringParts, ";"))
	}

	filename := fmt.Sprintf("gin_export%s.csv", time.Now().Format("20060102_1504"))
	c.Writer.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))
	c.Data(200, "text/csv", []byte(strings.Join(rows, "\n")))
	return nil
}
