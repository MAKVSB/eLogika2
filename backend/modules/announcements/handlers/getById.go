package handlers

import (
	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/modules/announcements/dtos"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
)

// @Description Newly created announcement
type AnnouncementGetByIdResponse struct {
	Data dtos.AnnouncementDTO `json:"data"`
}

// @Summary Get announcement by id
// @Tags Announcements
// @Security ApiKeyAuth
// @Produce  json
// @Param courseId path int true "ID of the corresponding course"
// @Param announcementId path int true "ID of the requested announcement"
// @Success 200 {object} AnnouncementGetByIdResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/courses/{courseId}/announcements/{announcementId} [get]
func AnnouncementGetByID(app *app.App, c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, params, _ := utils.GetRequestData[
		struct {
			CourseID       uint `uri:"courseId" binding:"required"`
			AnnouncementID uint `uri:"announcementId" binding:"required"`
		},
		any,
	](c)
	if err != nil {
		return err
	}

	// TODO validate from here

	announcement, err := app.AnnouncementSrv.GetAnnouncementByID(initializers.DB, &params.CourseID, params.AnnouncementID, userData.ID, userRole, nil, true, nil)
	if err != nil {
		return err
	}

	filesToken, err := utils.GetFilesToken(c, userData.ID, announcement.ContentFiles)
	if err != nil {
		return err
	}

	c.JSON(200, AnnouncementGetByIdResponse{
		Data: dtos.AnnouncementDTO{}.From(announcement, filesToken),
	})
	return nil
}
