package handlers

import (
	"fmt"

	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/modules/tests/dtos"
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
)

type ListAvailableTestsResponse struct {
	Instances []dtos.TestInstanceStudentListItemDTO `json:"instances"`
	Items     []dtos.StudentTestDTO                 `json:"items"`
	Practise  []dtos.StudentTestDTO                 `json:"practise"`
}

// @Summary List tests that user is allowed to write
// @Tags Tests
// @Security ApiKeyAuth
// @Produce  json
// @Param courseId path int true "ID of the corresponding course"
// @Success 200 {object} ListAvailableTestsResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/courses/{courseId}/tests/available [get]
func ListAvailable(app *app.App, c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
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

	if userRole != enums.CourseUserRoleStudent {
		return &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
			Details: "Code: 82",
		}
	}

	// 1. Load currently active instances
	activeInstances, err := app.TestSrv.GetStudentOnlineInstances(initializers.DB, userData.ID)
	if err != nil {
		return err
	}
	activeInstancesDtos := make([]dtos.TestInstanceStudentListItemDTO, 0)
	for _, ai := range activeInstances {
		activeInstancesDtos = append(activeInstancesDtos, dtos.TestInstanceStudentListItemDTO{}.From(ai))
	}

	// 2. Load joined terms and show startable tests
	joinedActiveTerms, err := app.TermSrv.GetJoinedActiveTerms(initializers.DB, params.CourseID, userData.ID)
	if err != nil {
		return err
	}

	availableTests := make([]dtos.StudentTestDTO, 0)
	for _, joinedActiveTerm := range joinedActiveTerms {
		itemTree, err := app.CourseItemSrv.LoadTree(initializers.DB, params.CourseID, joinedActiveTerm.CourseItemID, userData.ID, userRole, nil, nil)
		if err != nil {
			// Term's course item is not visible to this student (e.g. created by
			// a tutor that is not theirs) - skip it instead of failing the whole list
			if err.Code == 404 {
				continue
			}
			return err
		}

		var walk func(*models.CourseItem) *common.ErrorResponse
		walk = func(courseItem *models.CourseItem) *common.ErrorResponse {
			switch courseItem.Type {
			case enums.CourseItemTypeActivity:
				return nil // Pass
			case enums.CourseItemTypeGroup:
				for _, child := range courseItem.Children {
					if err := walk(child); err != nil {
						return err
					}
				}
				return nil
			case enums.CourseItemTypeTest:
				attemptsLeft, _, err := app.CourseItemSrv.GetAttemptsLeft(initializers.DB, params.CourseID, courseItem.ID, userData.ID, joinedActiveTerm)
				if err != nil {
					return err
				}

				if !courseItem.TestDetail.IsPaper {
					noRunning, err := app.TestSrv.CheckAnotherInstanceNotRunning(initializers.DB, courseItem.ID, userData.ID)
					if err != nil {
						return err
					}
					availableTests = append(availableTests, dtos.StudentTestDTO{
						TermID:         joinedActiveTerm.ID,
						TermName:       joinedActiveTerm.Name,
						CourseItemId:   courseItem.ID,
						CourseItemName: courseItem.Name,
						TriesLeft:      uint(attemptsLeft),
						ActiveFrom:     joinedActiveTerm.ActiveFrom,
						ActiveTo:       joinedActiveTerm.ActiveTo,
						CanStart:       attemptsLeft != 0 && noRunning,
					})
				}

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

	// 3. Load practise tests
	practiseTests, err := app.TestSrv.ListPractiseTests(initializers.DB, params.CourseID, userData.ID)
	if err != nil {
		return err
	}

	availablePractiseTests := make([]dtos.StudentTestDTO, 0)
	for _, practiseTest := range practiseTests {
		attemptsLeft, _, err := app.CourseItemSrv.GetAttemptsLeft(initializers.DB, params.CourseID, practiseTest.ID, userData.ID, nil)
		if err != nil {
			return err
		}

		if !practiseTest.TestDetail.IsPaper {
			noRunning, err := app.TestSrv.CheckAnotherInstanceNotRunning(initializers.DB, practiseTest.ID, userData.ID)
			if err != nil {
				return err
			}
			availablePractiseTests = append(availablePractiseTests, dtos.StudentTestDTO{
				TermID:         0,
				TermName:       "",
				CourseItemId:   practiseTest.ID,
				CourseItemName: practiseTest.Name,
				TriesLeft:      uint(attemptsLeft),
				CanStart:       attemptsLeft != 0 && noRunning,
			})
		}
	}

	c.JSON(200, ListAvailableTestsResponse{
		Instances: activeInstancesDtos,
		Items:     availableTests,
		Practise:  availablePractiseTests,
	})
	return nil
}
