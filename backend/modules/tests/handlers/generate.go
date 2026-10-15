package handlers

import (
	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/initializers"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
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
func Generate(app *app.App, c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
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

	if userRole == enums.CourseUserRoleStudent {
		return &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
			Details: "Code: 71",
		}
	}

	courseItem, err := app.CourseItemSrv.GetCourseItemByID(initializers.DB, params.CourseID, params.CourseItemID, userData.ID, userRole, nil, true, nil)
	if err != nil {
		return err
	}
	if !courseItem.IsManagable {
		return &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
			Details: "Code: 75",
		}
	}

	if err := utils.Transaction(initializers.DB, func(tx *gorm.DB) error {
		if reqData.Variants != nil && *reqData.Variants != 0 {
			err := app.TestSrv.GenerateTestMulti(
				tx,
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
				return err
			}
		} else if reqData.UsersAll || len(reqData.UsersIDs) != 0 {
			err := app.TestSrv.GenerateTestUsers(
				tx,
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
				return err
			}
		} else {
			return &common.ErrorResponse{
				Code:    404,
				Message: "One of available inputs must be specified",
			}
		}
		return nil
	}); err != nil {
		return err
	}

	c.JSON(200, TestGeneratorResponse{
		Success: true,
	})

	return nil
}
