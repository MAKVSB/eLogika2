package handlers

import (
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
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type StudentCourseItemListResponse struct {
	Items       []dtos.StudentCourseItemDTO       `json:"items"`
	TotalPoints float64                           `json:"totalPoints"`
	TotalMin    float64                           `json:"totalMin"`
	TotalMax    float64                           `json:"totalMax"`
	TotalPassed bool                              `json:"totalPassed"`
	Results     []dtos.StudentCourseItemResultDTO `json:"results"`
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
func ListForStudent(c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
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

	// Check role validity
	if err := auth.GetClaimCourseRole(userData, params.CourseID, userRole); err != nil {
		return err
	}
	// If not admin, garant, or tutor
	if userRole != enums.CourseUserRoleStudent {
		return &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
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
		Order("course_item_results.course_item_id, Term.active_from, course_item_results.created_at DESC").
		Find(&results).Error; err != nil {
		return &common.ErrorResponse{
			Code:    500,
			Message: "Failed to fetch student restuls",
			Details: err.Error(),
		}
	}

	for _, res := range results {
		if res.CourseItem.Type == enums.CourseItemTypeTest {
			if !res.CourseItem.TestDetail.ShowResults {
				if res.Term.ActiveTo.After(time.Now()) {
					res.Points = 0
					res.Final = false
				}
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

	var rootCourseItems []models.CourseItem
	if err := initializers.DB.
		Where("course_id = ?", params.CourseID).
		Where("parent_id is NULL").
		Where("study_form = ?", courseUser.StudyForm).
		Joins("ActivityDetail").
		Joins("GroupDetail").
		Joins("TestDetail").
		Preload("Children", func(db *gorm.DB) *gorm.DB {
			return db.
				Joins("ActivityDetail").
				Joins("GroupDetail").
				Joins("TestDetail")
		}).
		Find(&rootCourseItems).Error; err != nil {
		return &common.ErrorResponse{
			Code:    500,
			Message: "Failed to fetch course items",
			Details: err.Error(),
		}
	}

	courseService := services.NewCourseService(repositories.NewCourseRepository())

	// Convert to DTOs
	totalPoints := float64(0)
	totalPassed := true
	dtoList := make([]dtos.StudentCourseItemDTO, len(rootCourseItems))
	for i, ci := range rootCourseItems {
		innerDto, innerPoints, innerPassed, innerMandatory, _ := courseService.CalculateItemResult(&ci, userData.ID, &results, false, false)
		dtoList[i] = innerDto
		totalPoints += innerPoints

		if innerMandatory {
			if !innerPassed {
				totalPassed = false
			}
		}
	}
	if totalPoints < course.PointsMin {
		totalPassed = false
	}

	dtoList2 := make([]dtos.StudentCourseItemResultDTO, len(results))
	for i, res := range results {
		dtoList2[i] = dtos.StudentCourseItemResultDTO{}.From(res)
	}

	c.JSON(200, StudentCourseItemListResponse{
		Items:       dtoList,
		Results:     dtoList2,
		TotalPoints: totalPoints,
		TotalMin:    course.PointsMin,
		TotalMax:    course.PointsMax,
		TotalPassed: totalPassed,
	})

	return nil
}
