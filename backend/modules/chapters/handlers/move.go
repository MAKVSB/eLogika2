package handlers

import (
	"elogika.vsb.cz/backend/auth"
	"elogika.vsb.cz/backend/initializers"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/chapters/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/repositories"
	"elogika.vsb.cz/backend/services"
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// @Description Newly created chapter
type ChapterMoveResponse struct {
	Childs []dtos.ChapterListItemDTO `json:"childs"`
}

// @Summary Move chapter order
// @Description Changes the ordering in relation to its parent
// @Tags Chapters
// @Security ApiKeyAuth
// @Produce  json
// @Param courseId path int true "ID of the corresponding course"
// @Param chapterId path int true "ID of the parent chapter"
// @Param direction path enums.MoveDirectionEnum true "Direction of the move"
// @Success 200 {object} ChapterMoveResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 422 {object} common.ErrorResponse "Data validation errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/courses/{courseId}/chapters/{chapterId}/move/{direction} [patch]
func ChapterMove(c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, params, _ := utils.GetRequestData[
		struct {
			CourseID  uint                    `uri:"courseId" binding:"required"`
			ChapterID uint                    `uri:"chapterId" binding:"required"`
			Direction enums.MoveDirectionEnum `uri:"direction" binding:"required"`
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
	// If not admin, garant, or tutor
	if userRole != enums.CourseUserRoleAdmin && userRole != enums.CourseUserRoleGarant && userRole != enums.CourseUserRoleTutor {
		return &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
		}
	}

	chapterSrv := services.NewChapterService(repositories.NewChapterRepository())

	var parentId *uint
	if err := utils.Transaction(initializers.DB, func(tx *gorm.DB) error {
		movingChapter, err := chapterSrv.GetChapterByID(tx, params.CourseID, params.ChapterID, userRole, nil, true, nil)
		if err != nil {
			return err
		}
		parentId = movingChapter.ParentID
		swapWithChapter, err := chapterSrv.GetNextInOrder(tx, params.CourseID, *movingChapter.ParentID, params.Direction, movingChapter.Order)
		if err != nil {
			return err
		}

		swapWithChapterOrder := swapWithChapter.Order
		movingChapterOrder := movingChapter.Order

		if err := tx.
			Model(&swapWithChapter).
			Update("order", movingChapterOrder).Error; err != nil {
			return &common.ErrorResponse{
				Code:    500,
				Message: "Failed to update chapter (1)",
			}
		}

		if err := tx.
			Model(&movingChapter).
			Update("order", swapWithChapterOrder).Error; err != nil {
			return &common.ErrorResponse{
				Code:    500,
				Message: "Failed to update chapter (2)",
			}
		}

		return nil
	}); err != nil {
		return err
	}

	resultChapters, err := chapterSrv.ListChildChapters(initializers.DB, parentId)
	if err != nil {
		return err
	}

	// Convert to DTOs
	dtoList := make([]dtos.ChapterListItemDTO, len(resultChapters))
	for i, c := range resultChapters {
		dtoList[i] = dtos.ChapterListItemDTO{}.From(c)
	}

	c.JSON(200, ChapterMoveResponse{
		Childs: dtoList,
	})
	return nil
}
