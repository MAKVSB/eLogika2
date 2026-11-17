package handlers

import (
	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type TestEvaluationRequest struct {
	CourseItemID uint  `json:"courseItemId" binding:"required"`
	TermID       *uint `json:"termId"`
	TestID       *uint `json:"testId"`
	InstanceID   *uint `json:"instanceId"`
}

type TestEvaluationResponse struct {
	Success bool `json:"success"`
}

// @Summary (Re)evaluates test
// @Tags Tests
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param courseId path int true "ID of the corresponding course"
// @Param instanceId path int true "ID of the corresponding test instance"
// @Param body body TestEvaluationRequest true "Ability to filter results"
// @Success 200 {object} EvaluateResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/courses/{courseId}/tests/evaluate [POST]

func TestEvaluate(app *app.App, c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, params, reqData := utils.GetRequestData[
		struct {
			CourseID uint `uri:"courseId" binding:"required"`
		},
		TestEvaluationRequest,
	](c)
	if err != nil {
		return err
	}

	// TODO validate from here

	// Check if tutor/garant can view/modify courseItem
	courseItem, err := app.CourseItemSrv.GetCourseItemByID(initializers.DB, params.CourseID, reqData.CourseItemID, userData.ID, userRole, nil, true, nil)
	if err != nil {
		return err
	}
	if !courseItem.IsManagable {
		return &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
			Details: "Code: 70",
		}
	}

	if err := utils.Transaction(initializers.DB, func(tx *gorm.DB) error {
		if reqData.InstanceID != nil {
			newInstance, pointsBefore, err := app.TestSrv.EvaluateInstance(tx, *reqData.InstanceID, &userData.ID, true)
			if err != nil {
				return err
			}

			err = app.CourseItemSrv.RepickAllResults(tx, params.CourseID, newInstance.ParticipantID)
			if err != nil {
				return err
			}

			// #region Notification
			pointsAfter := newInstance.Result.Points + newInstance.Result.BonusPoints
			if pointsAfter != pointsBefore {
				course, err := app.CourseSrv.GetCourseByID(tx, params.CourseID, userData.ID, userRole, nil, false, nil)
				if err != nil {
					return err
				}

				notification, _ := models.CreateNotification(
					newInstance.ParticipantID,
					enums.NotificationEventGradeChanged,
					enums.NotificationEventGradeChangedData{
						TutorName:      userData.FullName(),
						CourseID:       params.CourseID,
						CourseName:     course.Name,
						CourseItemName: courseItem.Name,
						TermName:       newInstance.Term.Name,
						Result:         pointsAfter,
					},
				)
				_ = app.NotificationSrv.SendNotificationAsync(tx, notification)
			}
			// #endregion Notification
		} else {
			var instanceIDs []uint
			query := tx.
				Model(models.TestInstance{}).
				Where("course_item_id = ?", courseItem.ID)

			if reqData.TermID != nil {
				query = query.Where("term_id = ?", reqData.TermID)
			}

			if reqData.TestID != nil {
				query = query.Where("test_id = ?", reqData.TestID)
			}

			if err := query.Pluck("id", &instanceIDs).Error; err != nil {
				return &common.ErrorResponse{
					Code:    500,
					Message: "Failed to fetch test",
					Details: err.Error(),
				}
			}

			for _, instanceID := range instanceIDs {

				newInstance, pointsBefore, err := app.TestSrv.EvaluateInstance(tx, instanceID, &userData.ID, true)
				if err != nil {
					return err
				}

				err = app.CourseItemSrv.RepickAllResults(tx, params.CourseID, newInstance.ParticipantID)
				if err != nil {
					return err
				}

				// #region Notification
				pointsAfter := newInstance.Result.Points + newInstance.Result.BonusPoints
				if pointsAfter != pointsBefore {
					course, err := app.CourseSrv.GetCourseByID(tx, params.CourseID, userData.ID, userRole, nil, false, nil)
					if err != nil {
						return err
					}

					notification, _ := models.CreateNotification(
						newInstance.ParticipantID,
						enums.NotificationEventGradeChanged,
						enums.NotificationEventGradeChangedData{
							TutorName:      userData.FullName(),
							CourseID:       params.CourseID,
							CourseName:     course.Name,
							CourseItemName: courseItem.Name,
							TermName:       newInstance.Term.Name,
							Result:         pointsAfter,
						},
					)
					_ = app.NotificationSrv.SendNotificationAsync(tx, notification)
				}
				// #endregion Notification

			}
		}

		return nil
	}); err != nil {
		return err
	}

	c.JSON(200, TestEvaluationResponse{
		Success: true,
	})

	return nil
}
