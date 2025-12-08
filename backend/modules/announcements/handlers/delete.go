package handlers

import (
	"elogika.vsb.cz/backend/auth"
	"elogika.vsb.cz/backend/initializers"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/services"
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
)

// @Description Newly created announcement
type AnnouncementDeleteResponse struct {
	Success bool `json:"success"`
}

// @Summary Modify announcement
// @Tags Announcements
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param courseId path int true "ID of the corresponding course"
// @Param announcementId path int true "ID of the updated announcement"
// @Param body body AnnouncementUpdateRequest true "New data for announcement"
// @Success 200 {object} AnnouncementUpdateResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 422 {object} common.ErrorResponse "Data validation errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/courses/{courseId}/announcements/{announcementId} [delete]
func AnnouncementDelete(c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, params, _ := utils.GetRequestData[
		struct {
			CourseID       *uint `uri:"courseId" binding:"required"`
			AnnouncementID uint  `uri:"announcementId" binding:"required"`
		},
		any,
	](c)
	if err != nil {
		return err
	}

	// TODO validate from here

	announcementService := services.AnnouncementService{}
	// Check role validity
	if err := auth.GetClaimCourseRole(userData, *params.CourseID, userRole); err != nil {
		return err
	}

	transaction := initializers.DB.Begin()

	// Get announcement
	announcement, err := announcementService.GetAnnouncementByID(transaction, params.CourseID, params.AnnouncementID, userData.ID, userRole, nil, true, nil)
	if err != nil {
		return err
	}

	announcement.UpdatedByID = userData.ID

	if err := transaction.Save(&announcement).Error; err != nil {
		transaction.Rollback()
		return &common.ErrorResponse{
			Code:    500,
			Message: "Failed to insert announcement",
		}
	}

	if err := initializers.DB.
		Delete(&announcement).Error; err != nil {
		return &common.ErrorResponse{
			Code:    500,
			Message: "Failed to unlink announcement from course",
			Details: err.Error(),
		}
	}

	c.JSON(200, AnnouncementDeleteResponse{
		Success: true,
	})
	return nil
}
