package handlers

import (
	"fmt"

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
	"gorm.io/gorm"
)

// @Description Newly created question
type TermsLeaveResponse struct {
	Success bool `json:"success"`
}

type TermsLeaveRequest struct {
	UserID *uint `json:"userId"`
}

// @Summary Join term as student
// @Tags Terms
// @Security ApiKeyAuth
// @Produce  json
// @Param courseId path int true "ID of the corresponding course"
// @Param termId path int true "ID of the corresponding term"
// @Success 200 {object} TermsLeaveResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 422 {object} common.ErrorResponse "Data validation errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/courses/{courseId}/terms/{termId} [delete]
func UserLeave(c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, params, reqData := utils.GetRequestData[
		struct {
			CourseID     uint `uri:"courseId" binding:"required"`
			CourseItemID uint `uri:"courseItemId" binding:"required"`
			TermID       uint `uri:"termId" binding:"required"`
		},
		TermsLeaveRequest,
	](c)
	if err != nil {
		return err
	}

	// Check role validity
	if err := auth.GetClaimCourseRole(userData, params.CourseID, userRole); err != nil {
		return err
	}

	// TODO validate from here

	courseItemSrv := services_course_item.NewCourseItemService(repositories.NewCourseItemRepository())
	termSrv := services.NewTermService(repositories.NewTermRepository())

	// If elevated role, check permissions for courseItem
	var joinUserId uint
	bypassChecks := false
	switch userRole {
	case enums.CourseUserRoleAdmin, enums.CourseUserRoleGarant, enums.CourseUserRoleTutor:
		courseItem, err := courseItemSrv.GetCourseItemByID(initializers.DB, params.CourseID, params.CourseItemID, userData.ID, userRole, nil, false, nil)
		if err != nil {
			return err
		}
		if !courseItem.IsManagable {
			return &common.ErrorResponse{
				Code:    403,
				Message: "Not enough permissions",
			}
		}

		if reqData.UserID != nil {
			joinUserId = *reqData.UserID
		} else {
			return &common.ErrorResponse{
				Code:    422,
				Message: "Student not specified",
			}
		}
		bypassChecks = true
	case enums.CourseUserRoleStudent:
		joinUserId = userData.ID
	default:
		panic(fmt.Sprintf("unexpected enums.CourseUserRoleEnum: %#v", userRole))
	}

	// Get joined metadata
	joinRecord, err := termSrv.GetJoinedStudents(initializers.DB, params.TermID, joinUserId)
	if err != nil {
		return err
	}

	// Get term and check if able to join/leave
	term, err := termSrv.GetTermByID(initializers.DB, params.CourseID, params.CourseItemID, params.TermID, joinUserId, enums.CourseUserRoleAdmin, nil, false, nil)
	if err != nil {
		return err
	}

	canLeaveErr, canLeaveErrCritical := termSrv.CanLeave(initializers.DB, joinRecord, term, joinUserId, userRole)
	if canLeaveErrCritical != nil {
		return canLeaveErrCritical
	}

	if canLeaveErr != nil && !bypassChecks {
		if errRes, ok := canLeaveErr.(common.ErrorResponse); ok {
			return &errRes
		} else {
			return &common.ErrorResponse{
				Code:    500,
				Message: "Failed to sign out of term",
				Details: canLeaveErr.Error(),
			}
		}
	}

	joinRecord.DeletedByID = &userData.ID

	if err := utils.Transaction(initializers.DB, func(tx *gorm.DB) error {

		if err := tx.Save(&joinRecord).Error; err != nil {
			return &common.ErrorResponse{
				Code:    500,
				Message: "Failed to leave term",
				Details: err.Error(),
			}
		}

		if err := tx.Delete(&joinRecord).Error; err != nil {
			return &common.ErrorResponse{
				Code:    500,
				Message: "Failed to leave term",
				Details: err.Error(),
			}
		}

		if err := courseItemSrv.RepickAllResults(tx, params.CourseID, joinUserId); err != nil {
			return err
		}
		return nil
	}); err != nil {
		return err
	}

	c.JSON(200, TermsLeaveResponse{
		Success: true,
	})
	return nil
}
