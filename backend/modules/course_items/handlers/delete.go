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
func Delete(app *app.App, c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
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

	// If not admin, garant, or tutor
	if userRole != enums.CourseUserRoleGarant && userRole != enums.CourseUserRoleTutor {
		return &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
			Details: "Code: 49",
		}
	}

	err = utils.Transaction(initializers.DB, func(tx *gorm.DB) error {
		modifier := func(db *gorm.DB) *gorm.DB {
			return db.Preload("Children").Preload("Terms")
		}
		courseItem, err := app.CourseItemSrv.GetCourseItemByID(tx, params.CourseID, params.CourseItemID, userData.ID, userRole, &modifier, false, nil)
		if err != nil {
			return err
		}

		if !courseItem.IsEditable {
			return &common.ErrorResponse{
				Code:    403,
				Message: "Not enough permissions",
				Details: "Code: 37",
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
	app.CourseItemSrv.InvalidateHierarchy(params.CourseID)

	c.JSON(200, CourseItemDeleteResponse{
		Success: true,
	})

	return nil
}
