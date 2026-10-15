package handlers

import (
	"time"

	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/announcements/dtos"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/utils"
	"elogika.vsb.cz/backend/utils/tiptap"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// @Description Request to insert new announcement
type AnnouncementInsertRequest struct {
	Title    string                `json:"title" validate:"min=1,max=100"`
	Content  *models.TipTapContent `json:"content" binding:"required"`
	Color    string                `json:"color" binding:"required" validate:"min=1,max=20"`
	Active   bool                  `json:"active"`
	TimeFrom *time.Time            `json:"timeFrom"`
	TimeTo   *time.Time            `json:"timeTo"`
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
func AnnouncementInsert(app *app.App, c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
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

	// If not admin, garant, or tutor
	if userRole != enums.CourseUserRoleGarant && userRole != enums.CourseUserRoleTutor && userRole != enums.CourseUserRoleAdmin {
		return &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
			Details: "Code: 11",
		}
	}

	if err := utils.ValidateTimeRange(reqData.TimeFrom, reqData.TimeTo); err != nil {
		return err
	}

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
		Active:        reqData.Active,
		TimeFrom:      reqData.TimeFrom,
		TimeTo:        reqData.TimeTo,
	}

	if err := utils.Transaction(initializers.DB, func(tx *gorm.DB) error {
		if err := tx.Save(&announcement).Error; err != nil {
			return &common.ErrorResponse{
				Code:    500,
				Message: "Failed to insert announcement",
			}
		}

		err = tiptap.FindAndSaveRelations(tx, userData.ID, reqData.Content, &announcement, "ContentFiles")
		if err != nil {
			return err
		}

		if err := tx.Save(&announcement).Error; err != nil {
			return &common.ErrorResponse{
				Code:    500,
				Message: "Failed to insert announcement",
			}
		}

		return nil
	}); err != nil {
		return err
	}

	announcement, err = app.AnnouncementSrv.GetAnnouncementByID(initializers.DB, params.CourseID, announcement.ID, userData.ID, userRole, nil, true, nil)
	if err != nil {
		return err
	}

	filesToken, err := utils.GetFilesToken(c, userData.ID, announcement.ContentFiles)
	if err != nil {
		return err
	}

	c.JSON(200, AnnouncementInsertResponse{
		Data: dtos.AnnouncementDTO{}.From(announcement, filesToken),
	})

	return nil
}
