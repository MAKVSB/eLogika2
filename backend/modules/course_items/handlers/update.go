package handlers

import (
	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/modules/course_items/dtos"
	"elogika.vsb.cz/backend/utils"
	"elogika.vsb.cz/backend/utils/tiptap"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ActivityDetailCourseItemUpdateRequest struct {
	Description    *models.TipTapContent `json:"description" ts_type:"JSONContent"`    // Assignemnt of activity
	ExpectedResult *models.TipTapContent `json:"expectedResult" ts_type:"JSONContent"` // Expected result of the activity
}

type GroupDetailCourseItemUpdateRequest struct {
	Choice    bool `json:"choice"`    // Is students can pick from child items
	ChooseMin uint `json:"chooseMin"` // Student must pick minimum of N items
	ChooseMax uint `json:"chooseMax"` // Student can pick maximum of N items
}

type TestDetailCourseItemUpdateRequest struct {
	TestType        enums.QuestionTypeEnum `json:"testType"`        // Further filters questions used for this test
	TimeLimit       uint                   `json:"timeLimit"`       // Time limit for this test
	ShowTest        bool                   `json:"showTest"`        // Show the exact test (questions)
	ShowCorrectness bool                   `json:"showCorrectness"` // Show what answers were correct
	AllowOffline    bool                   `json:"allowOffline"`    // Allow offline answer sending
	IsPaper         bool                   `json:"isPaper"`         // Test is written physically on paper
	IPRanges        string                 `json:"ipRanges"`        // Allowed ip ranges to write a test
	TestTemplateID  uint                   `json:"testTemplateId"`  // Id of selected test template
	RRWeb           bool                   `json:"rrweb"`
}

// @Description Request to update course item
type CourseItemUpdateRequest struct {
	Name              string                      `json:"name" validate:"min=1,max=100"` // Name
	PointsMin         uint                        `json:"pointsMin"`                     // Minimum number of points to pass
	PointsMax         uint                        `json:"pointsMax"`                     // Maximum number of points
	Mandatory         bool                        `json:"mandatory"`                     // Passing is mandatory
	StudyForm         enums.StudyFormEnum         `json:"studyForm"`                     // Study form (allows only students of the same type to join)
	MaxAttempts       uint                        `json:"maxAttempts"`                   // Maximum attempts to sign up to this item
	AllowNegative     bool                        `json:"allowNegative"`                 // Allow passing negative points outside of this item
	EvaluateByAttempt enums.EvaluateByAttemptEnum `json:"evaluateByAttempt"`             // Evaluation mode
	IncludeInResults  bool                        `json:"includeInResults"`              // Include in overall results
	ManagedBy         enums.CourseUserRoleEnum    `json:"managedBy"`                     // Item managed by

	ActivityDetail *ActivityDetailCourseItemUpdateRequest `json:"activityDetail" validate:"optional"` // Additional data for type ACTIVITY (homework, project, ...)
	TestDetail     *TestDetailCourseItemUpdateRequest     `json:"testDetail" validate:"optional"`     // Additional data for type TEST
	GroupDetail    *GroupDetailCourseItemUpdateRequest    `json:"groupDetail" validate:"optional"`    // additional data for type GROUP

	Version uint `json:"version"` // Version signature to prevent concurrency problems
}

// @Description Newly updated course item
type CourseItemUpdateResponse struct {
	Data dtos.CourseItemDTO `json:"data"`
}

// @Summary Update course item
// @Tags CourseItems
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param courseId path int true "ID of the corresponding course"
// @Param body body CourseItemUpdateRequest true "New data for question"
// @Success 200 {object} CourseItemUpdateResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 422 {object} common.ErrorResponse "Data validation errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/courses/{courseId}/items [put]
func Update(app *app.App, c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, params, reqData := utils.GetRequestData[
		struct {
			CourseID     uint `uri:"courseId" binding:"required"`
			CourseItemID uint `uri:"courseItemId" binding:"required"`
		},
		CourseItemUpdateRequest,
	](c)
	if err != nil {
		return err
	}

	// TODO validate from here

	// If not admin, garant, or tutor
	if userRole != enums.CourseUserRoleGarant && userRole != enums.CourseUserRoleTutor {
		return &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
			Details: "Code: 41",
		}
	}

	if err := utils.Transaction(initializers.DB, func(tx *gorm.DB) error {
		courseItem, err := app.CourseItemSrv.GetCourseItemByID(tx, params.CourseID, params.CourseItemID, userData.ID, userRole, nil, true, &reqData.Version)
		if err != nil {
			return err
		}

		if !courseItem.IsEditable {
			return &common.ErrorResponse{
				Code:    403,
				Message: "Not enough permissions",
				Details: "Code: 39",
			}
		}

		if reqData.TestDetail != nil && reqData.TestDetail.IPRanges != "" {
			if !utils.IsValidIPCondition(reqData.TestDetail.IPRanges) {
				return &common.ErrorResponse{
					Code:    422,
					Message: "Validation failed",
					Details: "IPRange string is not valid",
					FormErrors: common.ErrorObject{
						"testDetail": common.ErrorObject{
							"ipRanges": "IPRange string is not valid string",
						},
					},
				}
			}
		}

		if reqData.IncludeInResults && userRole != enums.CourseUserRoleGarant {
			return &common.ErrorResponse{
				Code:    422,
				Message: "Validation failed",
				Details: "Item created by tutor cannot be included in results",
				FormErrors: common.ErrorObject{
					"includeInResults": "Item created by tutor cannot be included in results",
				},
			}
		}

		pointsMaxChanged := courseItem.PointsMax != reqData.PointsMax

		courseItem.Version = courseItem.Version + 1
		courseItem.Name = reqData.Name
		courseItem.PointsMin = reqData.PointsMin
		courseItem.PointsMax = reqData.PointsMax
		courseItem.Mandatory = reqData.Mandatory
		courseItem.MaxAttempts = reqData.MaxAttempts
		courseItem.AllowNegative = reqData.AllowNegative
		courseItem.EvaluateByAttempt = reqData.EvaluateByAttempt
		courseItem.IncludeInResults = reqData.IncludeInResults
		courseItem.ManagedBy = reqData.ManagedBy

		switch courseItem.Type {
		case enums.CourseItemTypeActivity:
			courseItem.ActivityDetail.Description = reqData.ActivityDetail.Description
			err = tiptap.FindAndSaveRelations(tx, userData.ID, reqData.ActivityDetail.Description, &courseItem.ActivityDetail, "DescriptionFiles")
			if err != nil {
				return err
			}
			courseItem.ActivityDetail.ExpectedResult = reqData.ActivityDetail.ExpectedResult
			err = tiptap.FindAndSaveRelations(tx, userData.ID, reqData.ActivityDetail.ExpectedResult, &courseItem.ActivityDetail, "ExpectedResultFiles")
			if err != nil {
				return err
			}

			if err := tx.Save(&courseItem.ActivityDetail).Error; err != nil {
				return &common.ErrorResponse{
					Code:    500,
					Message: "Failed to update activity",
					Details: "Failed to save object",
				}
			}
		case enums.CourseItemTypeGroup:
			courseItem.GroupDetail.Choice = reqData.GroupDetail.Choice
			courseItem.GroupDetail.ChooseMin = reqData.GroupDetail.ChooseMin
			courseItem.GroupDetail.ChooseMax = reqData.GroupDetail.ChooseMax
			if err := tx.Save(&courseItem.GroupDetail).Error; err != nil {
				return &common.ErrorResponse{
					Code:    500,
					Message: "Failed to update group",
					Details: "Failed to save object",
				}
			}
		case enums.CourseItemTypeTest:
			if userRole != enums.CourseUserRoleGarant && reqData.TestDetail.TestType == enums.QuestionTypeExam {
				return &common.ErrorResponse{
					Code:    409,
					Message: "Failed to update test",
					Details: "Exam type \"test\" can be only created by garant",
				}
			}
			courseItem.TestDetail.TestType = reqData.TestDetail.TestType
			courseItem.TestDetail.TimeLimit = reqData.TestDetail.TimeLimit
			courseItem.TestDetail.ShowTest = reqData.TestDetail.ShowTest
			courseItem.TestDetail.ShowCorrectness = reqData.TestDetail.ShowCorrectness
			courseItem.TestDetail.AllowOffline = reqData.TestDetail.AllowOffline
			courseItem.TestDetail.IsPaper = reqData.TestDetail.IsPaper
			courseItem.TestDetail.IPRanges = reqData.TestDetail.IPRanges
			courseItem.TestDetail.TestTemplateID = reqData.TestDetail.TestTemplateID
			courseItem.TestDetail.RRWeb = reqData.TestDetail.RRWeb
			if err := tx.Save(&courseItem.TestDetail).Error; err != nil {
				return &common.ErrorResponse{
					Code:    500,
					Message: "Failed to update test",
					Details: "Failed to save object",
				}
			}
		}

		if err := tx.Save(&courseItem).Error; err != nil {
			return &common.ErrorResponse{
				Code:    500,
				Message: "Failed to update course item",
				Details: err.Error(),
			}
		}

		if pointsMaxChanged && courseItem.Type == enums.CourseItemTypeTest {
			if err := recalculateTests(app, tx, courseItem, userData, userRole); err != nil {
				return err
			}
		}

		return nil
	}); err != nil {
		return err
	}
	app.CourseItemSrv.InvalidateHierarchy(params.CourseID)

	courseItem, err := app.CourseItemSrv.GetCourseItemByID(initializers.DB, params.CourseID, params.CourseItemID, userData.ID, userRole, nil, true, nil)
	if err != nil {
		return err
	}

	var filesList []*models.File
	if courseItem.ActivityDetail != nil {
		filesList = append(filesList, courseItem.ActivityDetail.DescriptionFiles...)
		filesList = append(filesList, courseItem.ActivityDetail.ExpectedResultFiles...)
	}

	filesToken, err := utils.GetFilesToken(c, userData.ID, filesList)
	if err != nil {
		return err
	}

	c.JSON(200, CourseItemUpdateResponse{
		Data: dtos.CourseItemDTO{}.From(courseItem, filesToken),
	})

	return nil
}

func recalculateTests(
	app *app.App,
	tx *gorm.DB,
	courseItem *models.CourseItem,
	userData authdtos.LoggedUserDTO,
	userRole enums.CourseUserRoleEnum,
) *common.ErrorResponse {
	changes, err := app.TestSrv.RecalculateCourseItemTests(tx, courseItem, &userData.ID)
	if err != nil {
		return err
	}

	if len(changes) == 0 {
		return nil
	}

	course, err := app.CourseSrv.GetCourseByID(tx, courseItem.CourseID, userData.ID, userRole, nil, false, nil)
	if err != nil {
		return err
	}

	for _, change := range changes {
		notification, _ := models.CreateNotification(
			change.Instance.ParticipantID,
			enums.NotificationEventGradeChanged,
			enums.NotificationEventGradeChangedData{
				TutorName:      userData.FullName(),
				CourseID:       courseItem.CourseID,
				CourseName:     course.Name,
				CourseItemName: courseItem.Name,
				TermName:       change.Instance.Term.Name,
				Result:         change.PointsAfter,
			},
		)
		_ = app.NotificationSrv.SendNotificationAsync(tx, notification)
	}

	return nil
}
