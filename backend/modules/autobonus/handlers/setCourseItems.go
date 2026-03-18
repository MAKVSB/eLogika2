package handlers

import (
	"elogika.vsb.cz/backend/auth"
	"elogika.vsb.cz/backend/initializers"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/repositories"
	"elogika.vsb.cz/backend/services"
	services_autobonus "elogika.vsb.cz/backend/services/autobonus"
	services_course_item "elogika.vsb.cz/backend/services/courseItem"
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// @Description Request to update announcement
type AutoBonusSetCourseItemsRequest struct {
	CourseItemIDs []uint `json:"courseItemIds"`
}

type AutoBonusSetCourseItemsResponse struct {
	Success bool `json:"success"`
}

// @Summary Define items to split bonus points between
// @Tags AutoBonus
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param courseId path int true "ID of the corresponding course"
// @Param body body AutoBonusSetCourseItemsRequest true "New data for announcement"
// @Success 200 {object} AutoBonusSetCourseItemsResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 422 {object} common.ErrorResponse "Data validation errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/courses/{courseId}/autobonus/settings [put]
func SetCourseItems(c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, params, reqData := utils.GetRequestData[
		struct {
			CourseID uint `uri:"courseId" binding:"required"`
		},
		AutoBonusSetCourseItemsRequest,
	](c)
	if err != nil {
		return err
	}

	// TODO validate from here

	if userRole != enums.CourseUserRoleGarant && userRole != enums.CourseUserRoleAdmin {
		return &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
		}
	}

	// Check role validity
	if err := auth.GetClaimCourseRole(userData, params.CourseID, userRole); err != nil {
		return err
	}

	courseItemService := services_course_item.NewCourseItemService(repositories.NewCourseItemRepository())
	courseService := services.NewCourseService(repositories.NewCourseRepository())
	autobonusService := services_autobonus.NewAutobonusService(repositories.NewAutobonusRepository())

	if err := utils.Transaction(initializers.DB, func(tx *gorm.DB) error {

		course, err := courseService.GetCourseByID(tx, params.CourseID, userData.ID, userRole, nil, false, nil)
		if err != nil {
			return err
		}

		// Update autobonus order
		course.AutoBonusOrder = make([]uint, len(reqData.CourseItemIDs))
		for i, courseItemID := range reqData.CourseItemIDs {
			courseItem, err := courseItemService.GetCourseItemByID(tx, params.CourseID, courseItemID, userData.ID, userRole, nil, false, nil)
			if err != nil {
				return err
			}
			course.AutoBonusOrder[i] = courseItem.ID
		}

		if err := tx.Save(&course).Error; err != nil {
			return &common.ErrorResponse{
				Code:    404,
				Message: "Failed to save points",
				Details: err.Error(),
			}
		}

		err = autobonusService.SplitBonusPointsAllStudents(tx, params.CourseID)
		if err != nil {
			return err
		}

		return nil
	}); err != nil {
		return err
	}

	c.JSON(200, AutoBonusSetCourseItemsResponse{
		Success: true,
	})
	return nil
}
