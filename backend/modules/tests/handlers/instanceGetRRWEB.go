package handlers

import (
	"elogika.vsb.cz/backend/auth"
	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/repositories"
	services_course_item "elogika.vsb.cz/backend/services/courseItem"
	services_test "elogika.vsb.cz/backend/services/test"
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
)

type TestInstanceGetRRWEBResponse struct {
	Events []models.TestInstanceRRWEB `json:"events"`
}

// @Summary Gets events associated with test instance
// @Tags Tests
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param instanceId path int true "ID of the corresponding test instance"
// @Success 200 {object} TestInstanceGetTelemetryResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/courses/{courseId}/tests/{courseItemId}/instance/{instanceId}/rrweb/{sessionToken} [GET]
func TestInstanceGetRRWEB(c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, params, _ := utils.GetRequestData[
		struct {
			CourseID     uint   `uri:"courseId" binding:"required"`
			CourseItemID uint   `uri:"courseItemId" binding:"required"`
			InstanceID   uint   `uri:"instanceId" binding:"required"`
			SessionToken string `uri:"sessionToken" binding:"required"`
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
	courseItem, err := courseItemService.GetCourseItemByID(initializers.DB, params.CourseID, params.CourseItemID, userData.ID, userRole, nil, false, nil)
	if err != nil {
		return err
	}
	if !courseItem.IsManagable {
		return &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
		}
	}

	testService := services_test.NewTestService(repositories.NewTestRepository())
	testInstance, err := testService.GetTestInstanceByID(initializers.DB, params.CourseID, params.InstanceID, userData.ID, userRole, nil, true, true, &courseItem.ID, nil)
	if err != nil {
		return err
	}

	var events []models.TestInstanceRRWEB
	if err := initializers.DB.WithContext(c).
		Where("test_instance_id = ?", testInstance.ID).
		Where("page_token = ?", params.SessionToken).
		Order("timestamp ASC").
		Find(&events).Error; err != nil {
		return &common.ErrorResponse{
			Code:    500,
			Message: "Failed to load RRWeb events",
		}
	}

	c.JSON(200, TestInstanceGetRRWEBResponse{
		Events: events,
	})

	return nil
}
