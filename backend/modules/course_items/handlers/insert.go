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

type ActivityDetailCourseItemInsertRequest struct {
	Description    *models.TipTapContent `json:"description" ts_type:"JSONContent"`    // Assignemnt of activity
	ExpectedResult *models.TipTapContent `json:"expectedResult" ts_type:"JSONContent"` // Expected result of the activity
}

type GroupDetailCourseItemInsertRequest struct {
	Choice    bool `json:"choice"`    // Is students can pick from child items
	ChooseMin uint `json:"chooseMin"` // Student must pick minimum of N items
	ChooseMax uint `json:"chooseMax"` // Student can pick maximum of N items
}

type TestDetailCourseItemInsertRequest struct {
	TestType        enums.QuestionTypeEnum `json:"testType"`                           // Further filters questions used for this test
	TimeLimit       uint                   `json:"timeLimit"`                          // Time limit for this test
	ShowTest        bool                   `json:"showTest"`                           // Show the exact test (questions)
	ShowCorrectness bool                   `json:"showCorrectness"`                    // Show what answers were correct
	AllowOffline    bool                   `json:"allowOffline"`                       // Allow offline answer sending
	IsPaper         bool                   `json:"isPaper"`                            // Test is written physically on paper
	IPRanges        string                 `json:"ipRanges"`                           // Allowed ip ranges to write a test
	TestTemplateID  uint                   `json:"testTemplateId" validate:"required"` // Id of selected test template
	RRWeb           bool                   `json:"rrweb"`
}

// @Description Request to insert new course item
type CourseItemInsertRequest struct {
	Name              string                      `json:"name" validate:"min=1,max=100"` // Name
	Type              enums.CourseItemTypeEnum    `json:"type"`                          // Type of item
	PointsMin         uint                        `json:"pointsMin"`                     // Minimum number of points to pass
	PointsMax         uint                        `json:"pointsMax"`                     // Maximum number of points
	Mandatory         bool                        `json:"mandatory"`                     // Passing is mandatory
	StudyForm         enums.StudyFormEnum         `json:"studyForm"`                     // Study form (allows only students of the same type to join)
	MaxAttempts       uint                        `json:"maxAttempts"`                   // Maximum attempts to sign up to this item
	AllowNegative     bool                        `json:"allowNegative"`                 // Allow passing negative points outside of this item
	ParentID          *uint                       `json:"parentId" validate:"optional"`  // Id of parent group object
	EvaluateByAttempt enums.EvaluateByAttemptEnum `json:"evaluateByAttempt"`             // Evaluation mode
	IncludeInResults  bool                        `json:"includeInResults"`              // Include in overall results
	ManagedBy         enums.CourseUserRoleEnum    `json:"managedBy"`                     // Item managed by

	ActivityDetail *ActivityDetailCourseItemInsertRequest `json:"activityDetail" validate:"optional"` // Additional data for type ACTIVITY (homework, project, ...)
	TestDetail     *TestDetailCourseItemInsertRequest     `json:"testDetail" validate:"optional"`     // Additional data for type TEST
	GroupDetail    *GroupDetailCourseItemInsertRequest    `json:"groupDetail" validate:"optional"`    // additional data for type GROUP
}

// @Description Newly created course item
type CourseItemInsertResponse struct {
	Data dtos.CourseItemDTO `json:"data"`
}

// @Summary Create new course item
// @Tags CourseItems
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param courseId path int true "ID of the corresponding course"
// @Param body body CourseItemInsertRequest true "New data for question"
// @Success 200 {object} CourseItemInsertResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 422 {object} common.ErrorResponse "Data validation errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/courses/{courseId}/items [post]
func Insert(app *app.App, c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, params, reqData := utils.GetRequestData[
		struct {
			CourseID uint `uri:"courseId" binding:"required"`
		},
		CourseItemInsertRequest,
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
			Details: "Code: 33",
		}
	}

	if reqData.Type == enums.CourseItemTypeGroup && reqData.ParentID != nil {
		return &common.ErrorResponse{
			Code:    422,
			Message: "Validation failed",
			Details: "Group cannot have a parent object",
		}
	}

	if reqData.Type == enums.CourseItemTypeTest && reqData.TestDetail.IPRanges != "" {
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

	courseItem := &models.CourseItem{
		Version:           1,
		CourseID:          params.CourseID,
		Name:              reqData.Name,
		Type:              reqData.Type,
		PointsMin:         reqData.PointsMin,
		PointsMax:         reqData.PointsMax,
		Mandatory:         reqData.Mandatory,
		ManagedBy:         reqData.ManagedBy,
		CreatedByID:       userData.ID,
		CreatedByRole:     userRole,
		StudyForm:         reqData.StudyForm,
		MaxAttempts:       reqData.MaxAttempts,
		AllowNegative:     reqData.AllowNegative,
		EvaluateByAttempt: reqData.EvaluateByAttempt,
		IncludeInResults:  reqData.IncludeInResults,
	}
	if reqData.ParentID != nil && *reqData.ParentID != uint(0) {
		courseItem.ParentID = reqData.ParentID
	}

	if err := utils.Transaction(initializers.DB, func(tx *gorm.DB) error {
		switch reqData.Type {
		case enums.CourseItemTypeActivity:
			innerCourseItem := models.CourseItemActivity{
				Description:    reqData.ActivityDetail.Description,
				ExpectedResult: reqData.ActivityDetail.ExpectedResult,
			}

			err = tiptap.FindAndSaveRelations(tx, userData.ID, reqData.ActivityDetail.Description, &innerCourseItem, "DescriptionFiles")
			if err != nil {
				return err
			}
			err = tiptap.FindAndSaveRelations(tx, userData.ID, reqData.ActivityDetail.ExpectedResult, &innerCourseItem, "ExpectedResultFiles")
			if err != nil {
				return err
			}

			if err := tx.Save(&innerCourseItem).Error; err != nil {
				return &common.ErrorResponse{
					Code:    500,
					Message: "Failed to insert activity",
					Details: "Failed to save object",
				}
			}

			courseItem.ActivityDetail = &innerCourseItem
			courseItem.ActivityDetailID = &innerCourseItem.ID
		case enums.CourseItemTypeGroup:
			innerCourseItem := models.CourseItemGroup{
				Choice:    reqData.GroupDetail.Choice,
				ChooseMin: reqData.GroupDetail.ChooseMin,
				ChooseMax: reqData.GroupDetail.ChooseMax,
			}
			if err := tx.Save(&innerCourseItem).Error; err != nil {
				return &common.ErrorResponse{
					Code:    500,
					Message: "Failed to insert activity",
					Details: "Failed to save object",
				}
			}

			courseItem.GroupDetail = &innerCourseItem
			courseItem.GroupDetailID = &innerCourseItem.ID
		case enums.CourseItemTypeTest:
			if userRole != enums.CourseUserRoleGarant && reqData.TestDetail.TestType == enums.QuestionTypeExam {
				return &common.ErrorResponse{
					Code:    409,
					Message: "Failed to insert test",
					Details: "Exam type test can be only created by garant",
				}
			}

			innerCourseItem := models.CourseItemTest{
				TestType:        reqData.TestDetail.TestType,
				TimeLimit:       reqData.TestDetail.TimeLimit,
				ShowTest:        reqData.TestDetail.ShowTest,
				ShowCorrectness: reqData.TestDetail.ShowCorrectness,
				AllowOffline:    reqData.TestDetail.AllowOffline,
				IsPaper:         reqData.TestDetail.IsPaper,
				IPRanges:        reqData.TestDetail.IPRanges,
				TestTemplateID:  reqData.TestDetail.TestTemplateID,
				RRWeb:           reqData.TestDetail.RRWeb,
			}
			if err := tx.Save(&innerCourseItem).Error; err != nil {
				return &common.ErrorResponse{
					Code:    500,
					Message: "Failed to insert test",
					Details: "Failed to save object",
				}
			}

			courseItem.TestDetail = &innerCourseItem
			courseItem.TestDetailID = &innerCourseItem.ID
		}

		if err := tx.Save(&courseItem).Error; err != nil {
			return &common.ErrorResponse{
				Code:    500,
				Message: "Failed to insert course item",
				Details: err.Error(),
			}
		}

		return nil
	}); err != nil {
		return err
	}
	app.CourseItemSrv.InvalidateHierarchy(params.CourseID)

	courseItem, err = app.CourseItemSrv.GetCourseItemByID(initializers.DB, params.CourseID, courseItem.ID, userData.ID, userRole, nil, true, nil)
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

	c.JSON(200, CourseItemInsertResponse{
		Data: dtos.CourseItemDTO{}.From(courseItem, filesToken),
	})

	return nil
}
