package handlers

import (
	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/modules/course_items/dtos"
	services_course_item "elogika.vsb.cz/backend/services/courseItem"
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// @Description Newly created courseItem
type CourseItemListResultsResponse struct {
	Data []dtos.CourseItemResultsDTO `json:"data"`
}

// @Summary Get courseItem by id
// @Tags CourseItems
// @Security ApiKeyAuth
// @Produce  json
// @Param courseId path int true "ID of the corresponding course"
// @Param courseItemId path int true "ID of the requested item"
// @Success 200 {object} CourseItemListResultsResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/courses/{courseId}/items/{courseItemId}/results [get]
func ListResults(app *app.App, c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, params, _ := utils.GetRequestData[
		struct {
			CourseID     uint `uri:"courseId" binding:"required"`
			CourseItemID uint `uri:"courseItemId" binding:"required"`
		},
		any,
	](c)
	if err != nil {
		return err
	}

	// TODO validate from here

	courseItem, err := app.CourseItemSrv.GetCourseItemByID(initializers.DB, params.CourseID, params.CourseItemID, userData.ID, userRole, nil, true, nil)
	if err != nil {
		return err
	}

	var courseItemIDs []uint
	courseItemIDs = append(courseItemIDs, courseItem.ID)
	for _, courseItemChildren := range courseItem.Children {
		courseItemIDs = append(courseItemIDs, courseItemChildren.ID)
	}

	studyFormFilter := func(db *gorm.DB) *gorm.DB {
		return db.Where("course_users.study_form = ?", courseItem.StudyForm)
	}

	users, err := app.CourseSrv.GetTeachedStudents(initializers.DB, params.CourseID, userData.ID, userRole, &studyFormFilter)
	if err != nil {
		return err
	}

	var results []*models.CourseItemResult
	if err := initializers.DB.
		InnerJoins("Term").
		Preload("CourseItem").
		Preload("CourseItem.Parent").
		Preload("TestInstance").
		Preload("ActivityInstance").
		Order("course_item_results.course_item_id, Term.active_from, course_item_results.created_at DESC").
		Where("course_item_results.course_item_id in ?", courseItemIDs).
		Find(&results).Error; err != nil {
		return &common.ErrorResponse{
			Code:    500,
			Message: "Failed to fetch student results",
			Details: err.Error(),
		}
	}

	var courseItemIds []uint

	// Convert to DTOs
	dtoList := make([]dtos.CourseItemResultsDTO, len(users))
	for i, u := range users {
		itemTree, err := app.CourseItemSrv.ViewResults(initializers.DB, params.CourseID, u.ID, &params.CourseItemID, userData.ID, userRole)
		if err != nil {
			return err
		}

		if len(courseItemIds) == 0 {
			var walk func(*services_course_item.CourseItemResult)
			walk = func(node *services_course_item.CourseItemResult) {
				courseItemIds = append(courseItemIds, node.CourseItem.ID)
				for _, child := range node.Children {
					walk(child)
				}
			}

			walk(itemTree)
		}

		var results []*models.CourseItemResult
		if err := initializers.DB.
			InnerJoins("Term").
			Preload("CourseItem").
			Preload("CourseItem.Parent").
			Preload("TestInstance").
			Preload("ActivityInstance").
			Order("course_item_results.course_item_id, Term.active_from, course_item_results.created_at DESC").
			Where("course_item_results.course_item_id in ?", courseItemIds).
			Where("course_item_results.student_id = ?", u.ID).
			Find(&results).Error; err != nil {
			return &common.ErrorResponse{
				Code:    500,
				Message: "Failed to fetch student results",
				Details: err.Error(),
			}
		}

		dtoList[i] = dtos.CourseItemResultsDTO{}.From(u)
		dtoList[i].Points = itemTree.Points
		dtoList[i].Passed = itemTree.RequirementsMet

		dtoList[i].Results = make([]*dtos.CourseItemResultDTO, len(results))
		for j, result := range results {
			res := dtos.CourseItemResultDTO{}.From(result)
			dtoList[i].Results[j] = &res
		}
	}

	c.JSON(200, CourseItemListResultsResponse{
		Data: dtoList,
	})

	return nil
}
