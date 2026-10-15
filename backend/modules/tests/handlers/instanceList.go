package handlers

import (
	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/initializers"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/modules/tests/dtos"
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
)

type TestInstanceListResponse struct {
	Items      []dtos.TestInstanceListItemDTO `json:"items"`
	ItemsCount int64                          `json:"itemsCount"`
}

type CategoryListRequest struct {
	common.SearchRequest
}

// @Summary List all available test instances of test
// @Tags Tests
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param courseId path int true "ID of the corresponding course"
// @Param body body CategoryListRequest true "Ability to filter results"
// @Success 200 {object} CategoryListResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/courses/{courseId}/tests/{testId} [get]
func ListInstance(app *app.App, c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, params, _, searchParams := utils.GetRequestDataWithSearch[
		struct {
			CourseID     uint  `uri:"courseId" binding:"required"`
			CourseItemId uint  `uri:"courseItemId" binding:"required"`
			TermId       *uint `uri:"termId"`
			TestID       uint  `uri:"testId" binding:"required"`
		},
		any,
	](c, "search")
	if err != nil {
		return err
	}

	// TODO validate from here

	// Check if tutor/garant can view/modify courseItem
	courseItem, err := app.CourseItemSrv.GetCourseItemByID(initializers.DB, params.CourseID, params.CourseItemId, userData.ID, userRole, nil, false, nil)
	if err != nil {
		return err
	}
	if !courseItem.IsManagable {
		return &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
			Details: "Code: 86",
		}
	}

	// Load data
	testInstances, testInstancesCount, err := app.TestSrv.ListTestInstances(initializers.DB, params.CourseItemId, params.TermId, params.TestID, userData.ID, userRole, nil, false, searchParams)
	if err != nil {
		return err
	}

	// Convert to DTOs
	dtoList := make([]dtos.TestInstanceListItemDTO, len(testInstances))
	for i, q := range testInstances {
		dtoList[i] = dtos.TestInstanceListItemDTO{}.From(q)
	}

	c.JSON(200, TestInstanceListResponse{
		Items:      dtoList,
		ItemsCount: testInstancesCount,
	})

	return nil
}
