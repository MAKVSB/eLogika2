package handlers

import (
	"time"

	"elogika.vsb.cz/backend/auth"
	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/repositories"
	"elogika.vsb.cz/backend/services"
	services_autobonus "elogika.vsb.cz/backend/services/autobonusService"
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// @Description Request to update announcement
type AutoBonusAsssignmentUpdateRequest struct {
	Updated            *map[uint]float64 `json:"updated"`
	ForceRecalculation *bool             `json:"forceRecalculation"`
}

type AutoBonusAsssignmentUpdateResponse struct {
	Success bool `json:"success"`
}

// @Summary Modify bonus points for users
// @Tags AutoBonus
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param courseId path int true "ID of the corresponding course"
// @Param body body AutoBonusAsssignmentUpdateRequest true "New data for announcement"
// @Success 200 {object} AutoBonusAsssignmentUpdateResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 422 {object} common.ErrorResponse "Data validation errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/courses/{courseId}/autobonus [put]
func Update(c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, params, reqData := utils.GetRequestData[
		struct {
			CourseID uint `uri:"courseId" binding:"required"`
		},
		AutoBonusAsssignmentUpdateRequest,
	](c)
	if err != nil {
		return err
	}

	// TODO validate from here
	// Check role validity
	if err := auth.GetClaimCourseRole(userData, params.CourseID, userRole); err != nil {
		return err
	}

	courseService := services.NewCourseService(repositories.NewCourseRepository())
	autobonusService := services_autobonus.NewAutobonusService(repositories.NewAutobonusRepository())

	transaction := initializers.DB.Begin()

	if reqData.Updated != nil {
		for student_id, points := range *reqData.Updated {
			modifier := func(db *gorm.DB) *gorm.DB {
				return db.Joins("AutoBonusAssignment", initializers.DB.Where("AutoBonusAssignment.course_id = ?", params.CourseID))
			}
			isTeached, student_data, err := courseService.IsStudentTeached(transaction, params.CourseID, userData.ID, userRole, &modifier, student_id)
			if err != nil {
				return err
			}
			if !isTeached {
				return &common.ErrorResponse{
					Code:       401,
					Message:    "Not teaching the student",
					FormErrors: common.ErrorObject{},
				}
			}

			if student_data.AutoBonusAssignment == nil {
				student_data.AutoBonusAssignment = &models.AutoBonusAssignment{
					ID:        0,
					CourseID:  params.CourseID,
					StudentID: student_id,
				}
			}

			student_data.AutoBonusAssignment.Points = points
			student_data.AutoBonusAssignment.AssignedByID = userData.ID
			student_data.AutoBonusAssignment.AssignedAt = time.Now()

			if err := transaction.Save(&student_data.AutoBonusAssignment).Error; err != nil {
				transaction.Rollback()
				return &common.ErrorResponse{
					Code:    404,
					Message: "Failed to save points",
					Details: err.Error(),
				}
			}

			err = autobonusService.SplitBonusPoints(transaction, params.CourseID, student_id)
			if err != nil {
				transaction.Rollback()
				return err
			}
		}
	}

	if reqData.ForceRecalculation != nil && *reqData.ForceRecalculation {
		err = autobonusService.SplitBonusPointsAllStudents(transaction, params.CourseID)
		if err != nil {
			transaction.Rollback()
			return err
		}
	}

	if err := transaction.Commit().Error; err != nil {
		transaction.Rollback()
		return &common.ErrorResponse{
			Code:    404,
			Message: "Failed to commit changes",
			Details: err.Error(),
		}
	}

	c.JSON(200, AutoBonusAsssignmentUpdateResponse{
		Success: true,
	})
	return nil
}
