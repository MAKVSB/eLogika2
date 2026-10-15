package handlers

import (
	"fmt"

	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/initializers"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// @Description Newly created question
type TermsJoinResponse struct {
	Success bool `json:"success"`
}

type TermsJoinRequest struct {
	UserID *uint `json:"userId"`
}

// @Summary Join term as student
// @Tags Terms
// @Security ApiKeyAuth
// @Produce  json
// @Param courseId path int true "ID of the corresponding course"
// @Param termId path int true "ID of the corresponding term"
// @Success 200 {object} TermsJoinResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 422 {object} common.ErrorResponse "Data validation errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/courses/{courseId}/terms/{termId} [post]
func UserJoin(app *app.App, c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, params, reqData := utils.GetRequestData[
		struct {
			CourseID     uint `uri:"courseId" binding:"required"`
			CourseItemID uint `uri:"courseItemId" binding:"required"`
			TermID       uint `uri:"termId" binding:"required"`
		},
		TermsJoinRequest,
	](c)
	if err != nil {
		return err
	}

	// TODO validate from here
	// If elevated role, check permissions for courseItem
	var joinUserId uint
	bypassChecks := false
	switch userRole {
	case enums.CourseUserRoleAdmin, enums.CourseUserRoleGarant, enums.CourseUserRoleTutor:
		courseItem, err := app.CourseItemSrv.GetCourseItemByID(initializers.DB, params.CourseID, params.CourseItemID, userData.ID, userRole, nil, false, nil)
		if err != nil {
			return err
		}
		if !courseItem.IsManagable {
			return &common.ErrorResponse{
				Code:    403,
				Message: "Not enough permissions",
				Details: "Code: 35",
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
		_, err := app.CourseItemSrv.GetCourseItemByID(initializers.DB, params.CourseID, params.CourseItemID, userData.ID, userRole, nil, false, nil)
		if err != nil {
			return err
		}

		joinUserId = userData.ID
	default:
		panic(fmt.Sprintf("unexpected enums.CourseUserRoleEnum: %#v", userRole))
	}

	if err := utils.Transaction(initializers.DB, func(tx *gorm.DB) error {
		// Get term and check if able to join/leave
		term, err := app.TermSrv.GetTermByID(tx, params.CourseID, params.CourseItemID, params.TermID, joinUserId, enums.CourseUserRoleAdmin, nil, false, nil)
		if err != nil {
			return err
		}

		_, err = app.TermSrv.JoinStudent(tx, term, joinUserId, bypassChecks, userData.ID, userRole)
		if err != nil {
			return err
		}

		if err := app.CourseItemSrv.RepickAllResults(tx, params.CourseID, joinUserId); err != nil {
			return err
		}

		return nil
	}); err != nil {
		return err
	}

	c.JSON(200, TermsJoinResponse{
		Success: true,
	})

	return nil
}
