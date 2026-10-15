package handlers

import (
	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/initializers"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
)

// @Description Request to update announcement
type AutoBonusGetCourseItemsResponse struct {
	CourseItemIDs []uint `json:"courseItemIds"`
}

// @Summary Get items defined to split bonus points between
// @Tags AutoBonus
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param courseId path int true "ID of the corresponding course"
// @Success 200 {object} AutoBonusGetCourseItemsResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 422 {object} common.ErrorResponse "Data validation errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/courses/{courseId}/autobonus/settings [get]
func GetCourseItems(app *app.App, c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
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

	// TODO validate from here

	if userRole != enums.CourseUserRoleTutor && userRole != enums.CourseUserRoleGarant && userRole != enums.CourseUserRoleAdmin {
		return &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
			Details: "Code: 13",
		}
	}

	course, err := app.CourseSrv.GetCourseByID(initializers.DB, params.CourseID, userData.ID, userRole, nil, false, nil)
	if err != nil {
		return err
	}

	var verifiedOrder []uint

	for _, courseItemID := range course.AutoBonusOrder {
		courseItem, err := app.CourseItemSrv.GetCourseItemByID(initializers.DB, params.CourseID, courseItemID, userData.ID, userRole, nil, false, nil)
		if err != nil {
			return err
		}
		verifiedOrder = append(verifiedOrder, courseItem.ID)
	}

	c.JSON(200, AutoBonusGetCourseItemsResponse{
		CourseItemIDs: verifiedOrder,
	})
	return nil
}
