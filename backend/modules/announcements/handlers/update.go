package handlers

import (
	"elogika.vsb.cz/backend/auth"
	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/announcements/dtos"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/repositories"
	"elogika.vsb.cz/backend/services"
	"elogika.vsb.cz/backend/utils"
	"elogika.vsb.cz/backend/utils/tiptap"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// @Description Request to update announcement
type AnnouncementUpdateRequest struct {
	Title   string                `json:"title"`
	Content *models.TipTapContent `json:"content" binding:"required"`
	Color   string                `json:"color" binding:"required"`
	Active  bool                  `json:"active"`
	Version uint                  `json:"version"` // Version signature to prevent concurrency problems
}

// @Description Newly created announcement
type AnnouncementUpdateResponse struct {
	Data dtos.AnnouncementDTO `json:"data"`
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
// @Router /api/v2/courses/{courseId}/announcements/{announcementId} [put]
func AnnouncementUpdate(c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, params, reqData := utils.GetRequestData[
		struct {
			CourseID       *uint `uri:"courseId" binding:"required"`
			AnnouncementID uint  `uri:"announcementId" binding:"required"`
		},
		AnnouncementUpdateRequest,
	](c)
	if err != nil {
		return err
	}

	// TODO validate from here

	announcementService := services.NewAnnouncementService(repositories.NewAnnouncementRepository())
	// Check role validity
	if err := auth.GetClaimCourseRole(userData, *params.CourseID, userRole); err != nil {
		return err
	}

	err = utils.Transaction(initializers.DB, func(tx *gorm.DB) error {
		// Get announcement
		announcement, err := announcementService.GetAnnouncementByID(tx, params.CourseID, params.AnnouncementID, userData.ID, userRole, nil, true, &reqData.Version)
		if err != nil {
			return err
		}

		// Update only selected values
		announcement.Version = announcement.Version + 1
		announcement.Title = reqData.Title
		err = tiptap.FindAndSaveRelations(tx, userData.ID, reqData.Content, &announcement, "ContentFiles")
		if err != nil {
			return err
		}
		announcement.Content = reqData.Content
		announcement.UpdatedByID = userData.ID
		announcement.Color = reqData.Color
		announcement.Active = reqData.Active

		if err := tx.Save(&announcement).Error; err != nil {
			return &common.ErrorResponse{
				Code:    500,
				Message: "Failed to update announcement",
				Details: err.Error(),
			}
		}

		return nil
	})
	if err != nil {
		return err
	}

	// Fetch updated data
	announcement, err := announcementService.GetAnnouncementByID(initializers.DB, params.CourseID, params.AnnouncementID, userData.ID, userRole, nil, true, nil)
	if err != nil {
		return err
	}

	c.JSON(200, AnnouncementUpdateResponse{
		Data: dtos.AnnouncementDTO{}.From(announcement),
	})
	return nil
}
