package handlers

import (
	"elogika.vsb.cz/backend/auth"
	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/repositories"
	services_test "elogika.vsb.cz/backend/services/test"
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
)

type TestGeneratorRequest struct {
	Variants              *uint                      `json:"variants"`
	UsersAll              bool                       `json:"usersAll"`
	UsersIDs              []uint                     `json:"usersIds"`
	Form                  enums.TestInstanceFormEnum `json:"form"  binding:"required"`
	SkipUsersWithInstance bool                       `json:"skipUsersWithInstance"`
	ForceUnique           bool                       `json:"forceUnique"`
}

type TestGeneratorResponse struct {
	Success bool `json:"success"`
}

// @Summary Generate tests based on input data
// @Tags Tests
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param courseId path int true "ID of the corresponding course"
// @Param body body TestGeneratorRequest true "Ability to filter results"
// @Success 200 {object} TestGeneratorResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/courses/{courseId}/tests/generate [post]
func Generate(c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, params, reqData := utils.GetRequestData[
		struct {
			CourseID     uint `uri:"courseId" binding:"required"`
			CourseItemID uint `uri:"courseItemId" binding:"required"`
			TermID       uint `uri:"termId" binding:"required"`
		},
		TestGeneratorRequest,
	](c)
	if err != nil {
		return err
	}

	// TODO validate from here

	// Check role validity
	if err := auth.GetClaimCourseRole(userData, params.CourseID, userRole); err != nil {
		return err
	}
	var courseItem *models.CourseItem
	// Check if tutor/garant can view/modify courseItem
	if userRole == enums.CourseUserRoleAdmin {
		if err := initializers.DB.
			Preload("TestDetail").
			Find(&courseItem, params.CourseItemID).Error; err != nil {
			return &common.ErrorResponse{
				Code:    403,
				Message: "Not enough permission for this item",
			}
		}
	} else if userRole == enums.CourseUserRoleGarant {
		if err := initializers.DB.
			Preload("TestDetail").
			Where("managed_by = ?", enums.CourseUserRoleGarant).
			Find(&courseItem, params.CourseItemID).Error; err != nil {
			return &common.ErrorResponse{
				Code:    403,
				Message: "Not enough permission for this item",
			}
		}
	} else if userRole == enums.CourseUserRoleTutor {
		if err := initializers.DB.
			Preload("TestDetail").
			Where("managed_by = ? AND created_by_id = ?", enums.CourseUserRoleTutor, userData.ID).
			Find(&courseItem, params.CourseItemID).Error; err != nil {
			return &common.ErrorResponse{
				Code:    403,
				Message: "Not enough permission for this item",
			}
		}
	} else {
		return &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
		}
	}

	transaction := initializers.DB.Begin()

	testService := services_test.NewTestService(repositories.NewTestRepository())

	if reqData.Variants != nil && *reqData.Variants != 0 {
		err := testService.GenerateTestMulti(
			transaction,
			params.CourseID,
			courseItem.TestDetail.TestTemplateID,
			params.TermID,
			userData.ID,
			userData.FamilyName+" "+userData.FirstName,
			courseItem.ID,
			int(*reqData.Variants),
			reqData.ForceUnique,
		)
		if err != nil {
			transaction.Rollback()
			return err
		}
	} else if reqData.UsersAll || len(reqData.UsersIDs) != 0 {
		err := testService.GenerateTestUsers(
			transaction,
			params.CourseID,
			courseItem.TestDetail.TestTemplateID,
			courseItem.ID,
			params.TermID,
			reqData.SkipUsersWithInstance,
			reqData.UsersAll,
			reqData.UsersIDs,
			userData.ID,
			reqData.ForceUnique,
			reqData.Form,
		)

		if err != nil {
			transaction.Rollback()
			return err
		}
	} else {
		transaction.Rollback()
		return &common.ErrorResponse{
			Code:    404,
			Message: "One of available inputs must be specified",
		}
	}

	if err := transaction.Commit().Error; err != nil {
		transaction.Rollback()
		return &common.ErrorResponse{
			Code:    500,
			Message: "Failed to commit changes",
		}
	}

	c.JSON(200, TestGeneratorResponse{
		Success: true,
	})

	return nil
}
