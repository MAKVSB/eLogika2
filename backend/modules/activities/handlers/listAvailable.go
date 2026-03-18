package handlers

import (
	"fmt"

	"elogika.vsb.cz/backend/auth"
	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/activities/dtos"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/repositories"
	"elogika.vsb.cz/backend/services"
	services_course_item "elogika.vsb.cz/backend/services/courseItem"
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
)

type ListAvailableActivitiesResponse struct {
	Instances []dtos.ActivityInstanceStudentListItemDTO `json:"instances"`
	Items     []dtos.StudentActivityDTO                 `json:"items"`
}

// @Summary List activities that user is allowed to submit
// @Tags Activities
// @Security ApiKeyAuth
// @Produce  json
// @Param courseId path int true "ID of the corresponding course"
// @Success 200 {object} ListAvailableActivitiesResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/courses/{courseId}/activities/available [get]
func ListAvailable(c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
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

	// TODO validate from here

	// Check role validity
	if err := auth.GetClaimCourseRole(userData, params.CourseID, userRole); err != nil {
		return err
	}

	if userRole != enums.CourseUserRoleStudent {
		return &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
		}
	}

	termSrv := services.NewTermService(repositories.NewTermRepository())
	activitySrv := services.NewActivityService(repositories.NewActivityRepository())
	courseItemSrv := services_course_item.NewCourseItemService(repositories.NewCourseItemRepository())

	// 1. Load currently active instances
	activeInstances, err := activitySrv.GetStudentOnlineInstances(initializers.DB, userData.ID)
	if err != nil {
		return err
	}
	activeInstancesDtos := make([]dtos.ActivityInstanceStudentListItemDTO, 0)
	for _, ai := range activeInstances {
		activeInstancesDtos = append(activeInstancesDtos, dtos.ActivityInstanceStudentListItemDTO{}.From(ai))
	}

	// 2. Load joined terms and show startable tests
	joinedActiveTerms, err := termSrv.GetJoinedActiveTerms(initializers.DB, userData.ID)
	if err != nil {
		return err
	}

	availableActivities := make([]dtos.StudentActivityDTO, 0)
	for _, joinedActiveTerm := range joinedActiveTerms {
		itemTree, err := courseItemSrv.LoadTree(initializers.DB, params.CourseID, joinedActiveTerm.CourseItemID, userData.ID, userRole, nil, nil)
		if err != nil {
			return err
		}

		var walk func(*models.CourseItem) *common.ErrorResponse
		walk = func(courseItem *models.CourseItem) *common.ErrorResponse {
			switch courseItem.Type {
			case enums.CourseItemTypeTest:
				return nil // Pass
			case enums.CourseItemTypeGroup:
				for _, child := range courseItem.Children {
					if err := walk(child); err != nil {
						return err
					}
				}
				return nil
			case enums.CourseItemTypeActivity:
				attemptsLeft, _, err := courseItemSrv.GetAttemptsLeft(initializers.DB, params.CourseID, courseItem.ID, userData.ID, joinedActiveTerm)
				if err != nil {
					return err
				}

				noRunning, err := activitySrv.CheckAnotherInstanceNotRunning(initializers.DB, courseItem.ID, userData.ID)
				if err != nil {
					return err
				}
				availableActivities = append(availableActivities, dtos.StudentActivityDTO{
					TermID:         joinedActiveTerm.ID,
					TermName:       joinedActiveTerm.Name,
					CourseItemId:   courseItem.ID,
					CourseItemName: courseItem.Name,
					TriesLeft:      uint(attemptsLeft),
					ActiveFrom:     joinedActiveTerm.ActiveFrom,
					ActiveTo:       joinedActiveTerm.ActiveTo,
					CanStart:       attemptsLeft != 0 && noRunning,
				})

				return nil
			default:
				panic(fmt.Sprintf("unexpected enums.CourseItemTypeEnum: %#v", courseItem.Type))
			}
		}
		err = walk(itemTree)
		if err != nil {
			return err
		}
	}

	c.JSON(200, ListAvailableActivitiesResponse{
		Instances: activeInstancesDtos,
		Items:     availableActivities,
	})
	return nil
}
