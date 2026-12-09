package handlers

import (
	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/initializers"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/autobonus/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AutoBonusAssignmentListsResponse struct {
	Items      []dtos.AutoBonusAsssignmentDTO `json:"items"`
	ItemsCount int                            `json:"itemsCount"`
}

// @Summary List bonus point assigned for automatic distribution
// @Tags AutoBonus
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param courseId path int true "ID of the corresponding course"
// @Param body body AnnouncementListRequest true "Ability to filter results"
// @Success 200 {object} AnnouncementListResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/courses/{courseId}/autobonus [get]
func List(app *app.App, c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, params, _ := utils.GetRequestData[
		struct {
			CourseID uint `uri:"courseId" binding:"required"`
		},
		any,
	](c)
	if err != nil {
		return err
	}

	// TODO validate from here 2
	modifier := func(db *gorm.DB) *gorm.DB {
		return db.
			Joins("AutoBonusAssignment", initializers.DB.Where("AutoBonusAssignment.course_id = ?", params.CourseID)).
			Preload("AutoBonusAssignment.AssignedBy")
	}
	teachedStudents, err := app.CourseSrv.GetTeachedStudents(initializers.DB, params.CourseID, userData.ID, userRole, &modifier)
	if err != nil {
		return err
	}

	// Convert to DTOs
	dtoList := make([]dtos.AutoBonusAsssignmentDTO, len(teachedStudents))
	for i, q := range teachedStudents {
		dtoList[i] = dtos.AutoBonusAsssignmentDTO{}.From(q)
	}

	c.JSON(200, AutoBonusAssignmentListsResponse{
		Items:      dtoList,
		ItemsCount: len(teachedStudents),
	})

	return nil
}
