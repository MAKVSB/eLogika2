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

type AnnouncementListResponse struct {
	Items      []dtos.AnnouncementListItemDTO `json:"items"`
	ItemsCount int64                          `json:"itemsCount"`
}

type AnnouncementListRequest struct {
	common.SearchRequest
}

// @Summary List all available announcements in course
// @Tags Announcements
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param courseId path int true "ID of the corresponding course"
// @Param body body AnnouncementListRequest true "Ability to filter results"
// @Success 200 {object} AnnouncementListResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/courses/{courseId}/announcements [get]
func List(app *app.App, c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, params, _, searchParams := utils.GetRequestDataWithSearch[
		struct {
			CourseID *uint `uri:"courseId" binding:"required"`
		},
		any,
	](c, "search")
	if err != nil {
		return err
	}

	// TODO validate from here 2
	announcements, announcementCount, err := app.AnnouncementSrv.ListAnnouncements(initializers.DB, params.CourseID, userData.ID, userRole, nil, false, searchParams, false)
	if err != nil {
		return err
	}

	// Convert to DTOs
	dtoList := make([]dtos.AnnouncementListItemDTO, len(announcements))
	for i, q := range announcements {
		dtoList[i] = dtos.AnnouncementListItemDTO{}.From(q)
	}

	c.JSON(200, AnnouncementListResponse{
		Items:      dtoList,
		ItemsCount: announcementCount,
	})
	return nil
}
