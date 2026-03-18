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
type TermsLeaveMultiResponse struct {
	Success bool `json:"success"`
}

type TermsLeaveMultiRequest struct {
	Mode   enums.TermLeaveMultiModeEnum `json:"mode"`
	Points float64                      `json:"points"`
}

// @Summary Sign out student by point amount
// @Tags Terms
// @Security ApiKeyAuth
// @Produce  json
// @Param courseId path int true "ID of the corresponding course"
// @Param termId path int true "ID of the corresponding term"
// @Param body body TermsLeaveMultiRequest true "Ability to filter results"
// @Success 200 {object} TermsLeaveMultiResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 422 {object} common.ErrorResponse "Data validation errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/courses/{courseId}/terms/{termId} [delete]
func UserLeaveMulti(c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, params, reqData := utils.GetRequestData[
		struct {
			CourseID     uint `uri:"courseId" binding:"required"`
			CourseItemID uint `uri:"courseItemId" binding:"required"`
			TermID       uint `uri:"termId" binding:"required"`
		},
		TermsLeaveMultiRequest,
	](c)
	if err != nil {
		return err
	}

	// Check role validity
	if err := auth.GetClaimCourseRole(userData, params.CourseID, userRole); err != nil {
		return err
	}

	if userRole != enums.CourseUserRoleAdmin && userRole != enums.CourseUserRoleGarant {
		return &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
		}
	}

	// TODO validate from here

	courseItemSrv := services_course_item.NewCourseItemService(repositories.NewCourseItemRepository())
	termSrv := services.NewTermService(repositories.NewTermRepository())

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

	if err := utils.Transaction(initializers.DB, func(tx *gorm.DB) error {
		joinedStudents, _, err := termSrv.ListJoinedStudents(
			tx,
			params.TermID,
			userData.ID,
			userRole,
			nil,
			false,
			nil,
			false,
			false,
			true,
		)
		if err != nil {
			return err
		}

		for _, js := range joinedStudents {
			jsData, err := courseItemSrv.PickResults(tx, params.CourseID, js.UserID, &params.TermID, &params.CourseItemID)
			if err != nil {
				return err
			}

			shouldSignout := false

			switch reqData.Mode {
			case enums.TermLeaveMultiModePointsBelow:
				if jsData.Points < reqData.Points {
					shouldSignout = true
				}
			case enums.TermLeaveMultiModeRequirementsNotMet:
				if !jsData.RequirementsMet {
					shouldSignout = true
				}
			default:
				panic(fmt.Sprintf("unexpected enums.TermLeaveMultiModeEnum: %#v", reqData.Mode))
			}

			if shouldSignout {
				js.DeletedByID = &userData.ID

				if err := tx.Save(&js).Error; err != nil {
					return &common.ErrorResponse{
						Code:    500,
						Message: "Failed to leave term",
						Details: err.Error(),
					}
				}

				if err := tx.Delete(&js).Error; err != nil {
					return &common.ErrorResponse{
						Code:    500,
						Message: "Failed to leave term",
						Details: err.Error(),
					}
				}
			}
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
