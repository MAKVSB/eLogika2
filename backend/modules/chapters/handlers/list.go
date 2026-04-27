package handlers

import (
	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/initializers"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/chapters/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
)

type ChapterListResponse struct {
	Items      []dtos.ChapterListItemDTO `json:"items"`
	ItemsCount int64                     `json:"itemsCount"`
}

type ChapterListRequest struct {
	common.SearchRequest
}

// @Summary List all available chapters in course
// @Tags Chapters
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param courseId path int true "ID of the corresponding course"
// @Param body body ChapterListRequest true "Ability to filter results"
// @Success 200 {object} ChapterListResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/courses/{courseId}/chapters [get]
func List(app *app.App, c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, params, _, searchParams := utils.GetRequestDataWithSearch[
		struct {
			CourseID uint `uri:"courseId" binding:"required"`
		},
		any,
	](c, "search")
	if err != nil {
		return err
	}

	// TODO validate from here

	chapters, chapterCount, err := app.ChapterSrv.ListChapters(initializers.DB, params.CourseID, userData.ID, userRole, nil, false, searchParams)
	if err != nil {
		return err
	}

	// Convert to DTOs
	dtoList := make([]dtos.ChapterListItemDTO, len(chapters))
	for i, q := range chapters {
		dtoList[i] = dtos.ChapterListItemDTO{}.From(q)
	}

	c.JSON(200, ChapterListResponse{
		Items:      dtoList,
		ItemsCount: chapterCount,
	})
	return nil
}
