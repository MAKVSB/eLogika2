package handlers

import (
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
func GetCourseItems(c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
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
		}
	}

	// Check role validity
	if err := auth.GetClaimCourseRole(userData, params.CourseID, userRole); err != nil {
		return err
	}

	courseService := services.NewCourseService(repositories.NewCourseRepository())

	course, err := courseService.GetCourseByID(initializers.DB, params.CourseID, userData.ID, userRole, nil, false, nil)
	if err != nil {
		return err
	}

	var verifiedOrder []uint

	for _, courseItemID := range course.AutoBonusOrder {
		courseItemService := services_course_item.NewCourseItemService(repositories.NewCourseItemRepository())
		courseItem, err := courseItemService.GetCourseItemByID(initializers.DB, params.CourseID, courseItemID, userData.ID, userRole, nil, false, nil)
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
