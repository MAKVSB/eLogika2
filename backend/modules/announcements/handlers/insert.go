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
)

// @Description Request to insert new announcement
type AnnouncementInsertRequest struct {
	Title   string                `json:"title"`
	Content *models.TipTapContent `json:"content" binding:"required"`
	Color   string                `json:"color" binding:"required"`
	Active  bool                  `json:"active"`
}

// @Description Newly created announcement
type AnnouncementInsertResponse struct {
	Data dtos.AnnouncementDTO `json:"data"`
}

// @Summary Create new announcement
// @Tags Announcements
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param courseId path int true "ID of the corresponding course"
// @Param body body AnnouncementInsertRequest true "New data for announcement"
// @Success 200 {object} AnnouncementInsertResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 422 {object} common.ErrorResponse "Data validation errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/courses/{courseId}/announcements [post]
func AnnouncementInsert(c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, params, reqData := utils.GetRequestData[
		struct {
			CourseID *uint `uri:"courseId" binding:"required"`
		},
		AnnouncementInsertRequest,
	](c)
	if err != nil {
		return err
	}

	// TODO validate from here

	// Check role validity
	if err := auth.GetClaimCourseRole(userData, *params.CourseID, userRole); err != nil {
		return err
	}
	// If not admin, garant, or tutor
	if userRole != enums.CourseUserRoleGarant && userRole != enums.CourseUserRoleTutor && userRole != enums.CourseUserRoleAdmin {
		return &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
		}
	}

	transaction := initializers.DB.Begin()

	//Create announcement
	announcement := &models.Announcement{
		ID:            0,
		CreatedByID:   userData.ID,
		CreatedByRole: userRole,
		UpdatedByID:   userData.ID,
		Version:       0,
		Title:         reqData.Title,
		Content:       reqData.Content,
		CourseID:      params.CourseID,
		Color:         reqData.Color,
	}

	if err := transaction.Save(&announcement).Error; err != nil {
		transaction.Rollback()
		return &common.ErrorResponse{
			Code:    500,
			Message: "Failed to insert announcement",
		}
	}

	err = tiptap.FindAndSaveRelations(transaction, userData.ID, reqData.Content, &announcement, "ContentFiles")
	if err != nil {
		return err
	}

	if err := transaction.Save(&announcement).Error; err != nil {
		transaction.Rollback()
		return &common.ErrorResponse{
			Code:    500,
			Message: "Failed to insert announcement",
		}
	}

	if err := transaction.Commit().Error; err != nil {
		transaction.Rollback()
		return &common.ErrorResponse{
			Code:    500,
			Message: "Failed to commit changes",
		}
	}

	announcementService := services.NewAnnouncementService(repositories.NewAnnouncementRepository())
	announcement, err = announcementService.GetAnnouncementByID(initializers.DB, params.CourseID, announcement.ID, userData.ID, userRole, nil, true, nil)
	if err != nil {
		return err
	}

	c.JSON(200, AnnouncementInsertResponse{
		Data: dtos.AnnouncementDTO{}.From(announcement),
	})

	return nil
}
