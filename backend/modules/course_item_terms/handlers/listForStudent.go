package handlers

import (
	"elogika.vsb.cz/backend/auth"
	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/modules/course_item_terms/dtos"
	"elogika.vsb.cz/backend/repositories"
	"elogika.vsb.cz/backend/services"
	services_course_item "elogika.vsb.cz/backend/services/courseItem"
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
)

type StudentTermsListResponse struct {
	Items      []dtos.StudentTermDTO `json:"items"`
	ItemsCount int64                 `json:"itemsCount"`
}

// @Summary List all available terms of student
// @Tags Terms
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param courseId path int true "ID of the corresponding course"
// @Param body body TermsListRequest true "Ability to filter results"
// @Success 200 {object} TermsListResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/courses/{courseId}/terms [get]
func ListForStudent(c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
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

	// Check role validity
	if err := auth.GetClaimCourseRole(userData, params.CourseID, userRole); err != nil {
		return err
	}
	// If not student
	if userRole != enums.CourseUserRoleStudent {
		return &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
		}
	}

	// TODO validate from here

	// Get student studyForm
	var studentData models.CourseUser
	if err := initializers.DB.
		Model(&models.CourseUser{}).
		Where("user_id = ?", userData.ID).
		Where("course_id = ?", params.CourseID).
		First(&studentData).Error; err != nil {
		return &common.ErrorResponse{
			Code:    500,
			Message: "Failed to fetch student tutors",
			Details: err.Error(),
		}
	}

	//Get visible items to student (in flatten version, not in tree)
	courseItemSrv := services_course_item.NewCourseItemService(repositories.NewCourseItemRepository())
	termSrv := services.NewTermService(repositories.NewTermRepository())

	roleModif, err := courseItemSrv.RoleBasedFilter(initializers.DB, params.CourseID, userRole, userData.ID)
	if err != nil {
		return err
	}

	// PADÁ TADY
	courseItems, _, err := courseItemSrv.ListCourseItems(initializers.DB, params.CourseID, userData.ID, userRole, roleModif, false, nil, false, "", string(*studentData.StudyForm))
	if err != nil {
		if err.Code == 403 && err.Message == "Not enough permissions" && courseItems != nil {
			// Special case, pass
		} else {
			return err
		}
	}

	courseItemIds := make([]uint, len(courseItems))
	for i, v := range courseItems {
		courseItemIds[i] = v.ID
	}

	// Get all terms that are linked to available course items
	terms, err := termSrv.GetAvailableTerms(initializers.DB, params.CourseID, courseItemIds, userData.ID, *studentData.StudyForm)
	if err != nil {
		return err
	}

	// Loop over terms and validate (and also convert to dto)
	dtoList := make([]dtos.StudentTermDTO, len(terms))
	for i, term := range terms {
		isJoined := false
		if term.Joined != nil {
			isJoined = true
		}

		freeSpaces, canJoinErr, canJoinErrCritical := termSrv.CanJoin(initializers.DB, term.Joined, term, userData.ID, false)
		if canJoinErrCritical != nil {
			return canJoinErrCritical
		}

		canLeaveErr, canLeaveErrCritical := termSrv.CanLeave(initializers.DB, term.Joined, term, userData.ID, userRole)
		if canLeaveErrCritical != nil {
			return canLeaveErrCritical
		}

		dtoList[i] = dtos.StudentTermDTO{}.From(term, freeSpaces, isJoined, canJoinErr == nil, canJoinErr, canLeaveErr == nil, canLeaveErr)
	}

	c.JSON(200, StudentTermsListResponse{
		Items:      dtoList,
		ItemsCount: int64(len(dtoList)),
	})

	return nil
}
