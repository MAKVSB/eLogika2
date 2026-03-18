package handlers

import (
	"elogika.vsb.cz/backend/auth"
	"elogika.vsb.cz/backend/initializers"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	services_course_item "elogika.vsb.cz/backend/services/courseItem"
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// @Description Newly updated course item
type CourseItemDeleteResponse struct {
	Success bool `json:"success"`
}

// @Summary Deletes course item
// @Tags CourseItems
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param courseId path int true "ID of the corresponding course"
// @Success 200 {object} CourseItemDeleteResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 422 {object} common.ErrorResponse "Data validation errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/courses/{courseId}/items [put]
func Delete(c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, params, _ := utils.GetRequestData[
		struct {
			CourseID     uint `uri:"courseId" binding:"required"`
			CourseItemID uint `uri:"courseItemId" binding:"required"`
		},
		any,
	](c)
	if err != nil {
		return err
	}

	// TODO validate from here

	// Check role validity
	if err := auth.GetClaimCourseRole(userData, params.CourseID, userRole); err != nil {
		return err
	}
	// If not admin, garant, or tutor
	if userRole != enums.CourseUserRoleGarant && userRole != enums.CourseUserRoleTutor {
		return &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
		}
	}

	courseItemService := services_course_item.CourseItemService{}

	err = utils.Transaction(initializers.DB, func(tx *gorm.DB) error {
		modifier := func(db *gorm.DB) *gorm.DB {
			return db.Preload("Children").Preload("Terms")
		}
		courseItem, err := courseItemService.GetCourseItemByID(tx, params.CourseID, params.CourseItemID, userData.ID, userRole, &modifier, false, nil)
		if err != nil {
			return err
		}

		if !courseItem.IsEditable {
			return &common.ErrorResponse{
				Code:    403,
				Message: "Not enough permissions",
			}
		}

		if len(courseItem.Children) != 0 {
			return &common.ErrorResponse{
				Code:    409,
				Message: "Failed to delete course item",
				Details: "Item has child objects",
			}
		}

		if len(courseItem.Terms) != 0 {
			return &common.ErrorResponse{
				Code:    409,
				Message: "Failed to delete course item",
				Details: "Item has terms",
			}
		}

		if err := tx.Delete(&courseItem).Error; err != nil {
			return &common.ErrorResponse{
				Code:    500,
				Message: "Failed to update course item",
			}

		}

		return nil
	})
	if err != nil {
		return err
	}

	c.JSON(200, CourseItemDeleteResponse{
		Success: true,
	})

	return nil
}
