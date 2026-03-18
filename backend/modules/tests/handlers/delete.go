package handlers

import (
	"elogika.vsb.cz/backend/auth"
	"elogika.vsb.cz/backend/initializers"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/repositories"
	services_course_item "elogika.vsb.cz/backend/services/courseItem"
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type TestDeleteResponse struct {
	Success bool `json:"success"`
}

// @Summary Deletes test and all its instances
// @Tags Tests
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param courseId path int true "ID of the corresponding course"
// @Param instanceId path int true "ID of the corresponding test instance"
// @Success 200 {object} TestGeneratorResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/courses/{courseId}/tests/{courseItemId}/instances/{testId} [delete]
func TestDelete(c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, params, _ := utils.GetRequestData[
		struct {
			CourseID     uint `uri:"courseId" binding:"required"`
			CourseItemID uint `uri:"courseItemId" binding:"required"`
			TestID       uint `uri:"testId" binding:"required"`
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

	courseItemService := services_course_item.NewCourseItemService(repositories.NewCourseItemRepository())
	_, err = courseItemService.GetCourseItemByID(initializers.DB, params.CourseID, params.CourseItemID, userData.ID, userRole, nil, false, nil)
	if err != nil {
		return err
	}

	testRepo := repositories.NewTestRepository()

	err = utils.Transaction(initializers.DB, func(tx *gorm.DB) error {
		modifier := func(db *gorm.DB) *gorm.DB {
			return db.Preload("Instances").Preload("Instances.Result")
		}
		test, err := testRepo.GetTestByID(tx, params.CourseID, params.TestID, userData.ID, &modifier, false)
		if err != nil {
			return err
		}

		for _, v := range test.Instances {
			if err := tx.
				Delete(&v.Result).Error; err != nil {
				return &common.ErrorResponse{
					Code:    403,
					Message: "Failed to delete instance result",
				}
			}

			if err := tx.
				Delete(&v).Error; err != nil {
				return &common.ErrorResponse{
					Code:    403,
					Message: "Failed to delete instance",
				}
			}
		}

		if err := tx.
			Delete(&test).Error; err != nil {
			return &common.ErrorResponse{
				Code:    403,
				Message: "Failed to delete test",
			}
		}

		return nil
	})
	if err != nil {
		return err
	}

	c.JSON(200, TestDeleteResponse{
		Success: true,
	})

	return nil
}
