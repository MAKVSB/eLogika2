package handlers

import (
	"elogika.vsb.cz/backend/app"
	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	authdtos "elogika.vsb.cz/backend/modules/auth/dtos"
	"elogika.vsb.cz/backend/modules/auth/tokens"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// @Description Request to insert new course
type CourseDuplicateRequest struct {
	Year          uint                       `json:"year" binding:"required"`     // Start year of academic year
	Semester      enums.SemesterEnum         `json:"semester" binding:"required"` // Semester of the above year
	ImportOptions models.CourseImportOptions `json:"importOptions" binding:"required"`
}

// @Description Newly created course
type CourseDuplicateResponse struct {
	Success bool `json:"success"`
}

// @Summary Duplicate course
// @Tags Courses
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param body body CourseDuplicateRequest true "New data for course"
// @Success 200 {object} CourseDuplicateResponse "Successful operation"
// @Failure 400 {object} common.ErrorResponse "Invalid resource or patch"
// @Failure 403 {object} common.ErrorResponse "Permission or atuhentication errors"
// @Failure 422 {object} common.ErrorResponse "Data validation errors"
// @Failure 500 {object} common.ErrorResponse "Fatal failure"
// @Router /api/v2/courses/{courseId}/duplicate [post]
func CourseDuplicate(app *app.App, c *gin.Context, userData authdtos.LoggedUserDTO, userRole enums.CourseUserRoleEnum) *common.ErrorResponse {
	// Load request data
	err, params, reqData := utils.GetRequestData[
		struct {
			CourseID uint `uri:"courseId" binding:"required"`
		},
		CourseDuplicateRequest,
	](c)
	if err != nil {
		return err
	}

	// TODO validate from here

	// Check role
	if userRole == enums.CourseUserRoleAdmin {
		return &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
			Details: "Code: 44",
		}
	}

	// Resolve the import provider and the IDs matching the import code. The provider is
	// resolved from the original course being duplicated, since the copy's ID doesn't exist
	// yet.
	provider, err := app.ImportFactory.ForCourse(params.CourseID)
	if err != nil {
		return err
	}
	importOptions, err := provider.ResolveCourseImportOptions(reqData.ImportOptions)
	if err != nil {
		return err
	}

	if err := utils.Transaction(initializers.DB, func(tx *gorm.DB) error {
		// Copy course
		var courseData *models.Course
		if err := tx.
			Preload("ContentFiles").
			First(&courseData, params.CourseID).Error; err != nil {
			return &common.ErrorResponse{
				Code:    500,
				Message: "Failed to read original course",
			}
		}

		// Set modified data
		courseData.Year = reqData.Year
		courseData.Semester = reqData.Semester
		courseData.ImportOptions = importOptions
		// Set new IDs
		courseData.ID = 0
		if err := tx.Save(&courseData).Error; err != nil {
			return &common.ErrorResponse{
				Code:    500,
				Message: "Failed to insert course",
			}
		}

		// Clone chapters
		chapterTranslationMap, err := CloneChapters(
			tx,
			params.CourseID,
			courseData.ID,
		)
		if err != nil {
			return err
		}

		// Try assign default course
		if courseData.ChapterID != nil {
			newDefaultChapterID := chapterTranslationMap[*courseData.ChapterID]
			courseData.ChapterID = &newDefaultChapterID
			if err := tx.Save(&courseData).Error; err != nil {
				return &common.ErrorResponse{
					Code:    500,
					Message: "Failed to insert course",
				}
			}
		}

		// Clone categories
		categoryTranslationMap, stepTranslationMap, err := CloneCategories(
			tx,
			params.CourseID,
			courseData.ID,
			chapterTranslationMap,
		)
		if err != nil {
			return err
		}

		// Clone questions
		err = CloneQuestions(
			tx,
			params.CourseID,
			courseData.ID,
			chapterTranslationMap,
			categoryTranslationMap,
			stepTranslationMap,
		)
		if err != nil {
			return err
		}

		// Clone templates
		templateTranslationMap, err := CloneTemplates(
			tx,
			params.CourseID,
			courseData.ID,
			chapterTranslationMap,
			categoryTranslationMap,
			stepTranslationMap,
		)
		if err != nil {
			return err
		}

		// Clone course items
		_, err = CloneCourseItems(
			tx,
			params.CourseID,
			courseData.ID,
			templateTranslationMap,
		)
		if err != nil {
			return err
		}

		// Clone users
		touchedUsers, err := CloneUsers(
			tx,
			params.CourseID,
			courseData.ID,
		)
		if err != nil {
			return err
		}

		//Revoke access tokens for touched users and admin
		for _, touchedUser := range touchedUsers {
			tokens.AccessToken{}.InvalidateByUserID(touchedUser)
		}

		if err := tx.Model(&models.User{}).Where("type = ?", enums.UserTypeAdmin).Pluck("id", &touchedUsers).Error; err != nil {
			return err
		}
		for _, touchedUser := range touchedUsers {
			tokens.AccessToken{}.InvalidateByUserID(touchedUser)
		}

		return nil
	}); err != nil {
		return err
	}

	c.JSON(200, CourseDuplicateResponse{
		Success: true,
	})
	return nil
}

func CloneChapters(dbRef *gorm.DB, sourceCourseID uint, newCourseId uint) (map[uint]uint, *common.ErrorResponse) {
	chapterTranslationMap := make(map[uint]uint)

	var chapters []*models.Chapter
	if err := dbRef.
		Preload("ContentFiles").
		Where("course_id = ?", sourceCourseID).
		Where("parent_id IS NULL").
		Find(&chapters).Error; err != nil {
		return nil, &common.ErrorResponse{
			Code:    500,
			Message: "Failed to insert course",
		}
	}

	var cloneChapter func(*models.Chapter) *common.ErrorResponse
	cloneChapter = func(chapter *models.Chapter) *common.ErrorResponse {
		oldChapterId := chapter.ID

		chapter.ID = 0
		chapter.CourseID = newCourseId
		if chapter.ParentID != nil {
			newParent := chapterTranslationMap[*chapter.ParentID]
			chapter.ParentID = &newParent
		}

		if err := dbRef.Save(&chapter).Error; err != nil {
			return &common.ErrorResponse{
				Code:    500,
				Message: "Failed to insert chapter",
			}
		}
		chapterTranslationMap[oldChapterId] = chapter.ID

		var childChapters []*models.Chapter
		if err := dbRef.
			Preload("ContentFiles").
			Where("course_id = ?", sourceCourseID).
			Where("parent_id = ?", oldChapterId).
			Find(&childChapters).Error; err != nil {
			return &common.ErrorResponse{
				Code:    500,
				Message: "Failed to insert course",
			}
		}

		for _, cc := range childChapters {
			if err := cloneChapter(cc); err != nil {
				return err
			}
		}
		return nil
	}

	for _, chapter := range chapters {
		cloneChapter(chapter)
	}

	return chapterTranslationMap, nil
}

func CloneCategories(dbRef *gorm.DB, sourceCourseID uint, newCourseId uint, chapterTranslationMap map[uint]uint) (map[uint]uint, map[uint]uint, *common.ErrorResponse) {
	categoryTranslationMap := make(map[uint]uint)
	stepTranslationMap := make(map[uint]uint)

	var categories []*models.Category
	if err := dbRef.
		Preload("Steps").
		Where("course_id = ?", sourceCourseID).
		Find(&categories).Error; err != nil {
		return nil, nil, &common.ErrorResponse{
			Code:    500,
			Message: "Failed to insert course",
		}
	}

	for _, cat := range categories {
		oldId := cat.ID

		cat.ID = 0
		cat.CourseID = newCourseId
		cat.ChapterID = chapterTranslationMap[cat.ChapterID]
		if err := dbRef.
			Omit("Steps").
			Save(&cat).Error; err != nil {
			return nil, nil, &common.ErrorResponse{
				Code:    500,
				Message: "Failed to insert course",
			}
		}
		categoryTranslationMap[oldId] = cat.ID

		for _, step := range cat.Steps {
			originalStepId := step.ID
			step.ID = 0
			step.CategoryID = categoryTranslationMap[step.CategoryID]
			if err := dbRef.
				Save(&step).Error; err != nil {
				return nil, nil, &common.ErrorResponse{
					Code:    500,
					Message: "Failed to insert course",
				}
			}
			stepTranslationMap[originalStepId] = step.ID
		}

		if err := dbRef.
			Model(&cat).
			Association("Steps").
			Replace(&cat.Steps); err != nil {
			return nil, nil, &common.ErrorResponse{
				Code:    500,
				Message: "Failed to insert course",
			}
		}

	}
	return categoryTranslationMap, stepTranslationMap, nil
}

func CloneQuestions(dbRef *gorm.DB, sourceCourseID uint, newCourseId uint, chapterTranslationMap map[uint]uint, categoryTranslationMap map[uint]uint, stepTranslationMap map[uint]uint) *common.ErrorResponse {
	var courseQuestions []*models.CourseQuestion
	if err := dbRef.
		Preload("Steps").
		Where("course_id = ?", sourceCourseID).
		Find(&courseQuestions).Error; err != nil {
		return &common.ErrorResponse{
			Code:    500,
			Message: "Failed to insert course",
		}
	}

	for _, courseQuestion := range courseQuestions {
		courseQuestion.ID = 0
		courseQuestion.CourseID = newCourseId
		courseQuestion.ChapterID = chapterTranslationMap[courseQuestion.ChapterID]
		if courseQuestion.CategoryID != nil {
			newCategoryId := categoryTranslationMap[*courseQuestion.CategoryID]
			courseQuestion.CategoryID = &newCategoryId
		}

		if err := dbRef.
			Omit("Steps").
			Save(&courseQuestion).Error; err != nil {
			return &common.ErrorResponse{
				Code:    500,
				Message: "Failed to insert course",
			}
		}

		for _, step := range courseQuestion.Steps {
			step.ID = stepTranslationMap[step.ID]
		}

		if err := dbRef.
			Model(&courseQuestion).
			Association("Steps").
			Replace(&courseQuestion.Steps); err != nil {
			return &common.ErrorResponse{
				Code:    500,
				Message: "Failed to insert course",
			}
		}
	}
	return nil
}

func CloneTemplates(dbRef *gorm.DB, sourceCourseID uint, newCourseId uint, chapterTranslationMap map[uint]uint, categoryTranslationMap map[uint]uint, stepTranslationMap map[uint]uint) (map[uint]uint, *common.ErrorResponse) {
	templateTranslationMap := make(map[uint]uint)

	var templates []*models.Template
	if err := dbRef.
		Preload("Blocks").
		Preload("Blocks.Segments").
		Preload("Blocks.Segments.Steps").
		Preload("Blocks.Segments.Questions").
		Where("course_id = ?", sourceCourseID).
		Find(&templates).Error; err != nil {
		return nil, &common.ErrorResponse{
			Code:    500,
			Message: "Failed to insert course",
		}
	}

	for _, template := range templates {
		oldTemplateId := template.ID
		template.ID = 0
		template.CourseID = newCourseId

		if err := dbRef.
			Omit("Blocks").
			Save(&template).Error; err != nil {
			return nil, &common.ErrorResponse{
				Code:    500,
				Message: "Failed to insert course",
			}
		}
		templateTranslationMap[oldTemplateId] = template.ID

		for _, block := range template.Blocks {
			block.ID = 0
			block.TemplateID = template.ID

			if err := dbRef.
				Omit("Segments").
				Save(&block).Error; err != nil {
				return nil, &common.ErrorResponse{
					Code:    500,
					Message: "Failed to insert course",
				}
			}

			for _, segment := range block.Segments {
				segment.ID = 0
				segment.TemplateBlockID = block.ID
				if segment.ChapterID != nil {
					newChapterId := chapterTranslationMap[*segment.ChapterID]
					segment.ChapterID = &newChapterId
				}

				if segment.CategoryID != nil {
					newCategoryId := categoryTranslationMap[*segment.CategoryID]
					segment.CategoryID = &newCategoryId
				}

				// Fix steps references
				if len(segment.Steps) > 0 {
					newStepsIds := make([]uint, len(segment.Steps))
					for p, v := range segment.Steps {
						newStepsIds[p] = stepTranslationMap[v.ID]
					}

					if err := dbRef.
						Where("id in ?", newStepsIds).
						Find(&segment.Steps).Error; err != nil {
						return nil, &common.ErrorResponse{
							Code:    500,
							Message: "Failed to insert course",
						}
					}
				}

				if err := dbRef.Save(&segment).Error; err != nil {
					return nil, &common.ErrorResponse{
						Code:    500,
						Message: "Failed to insert course",
					}
				}

			}
		}
	}

	return templateTranslationMap, nil
}

func CloneCourseItems(dbRef *gorm.DB, sourceCourseID uint, newCourseId uint, templateTranslationMap map[uint]uint) (map[uint]uint, *common.ErrorResponse) {
	itemTranslationMap := make(map[uint]uint)

	var courseItems []*models.CourseItem
	if err := dbRef.
		Preload("ActivityDetail").
		Preload("ActivityDetail.DescriptionFiles").
		Preload("ActivityDetail.ExpectedResultFiles").
		Preload("TestDetail").
		Preload("GroupDetail").
		Where("course_id = ?", sourceCourseID).
		Order("parent_id ASC").
		Find(&courseItems).Error; err != nil {
		return nil, &common.ErrorResponse{
			Code:    500,
			Message: "Failed to insert course",
		}
	}

	for _, item := range courseItems {
		oldItemId := item.ID
		item.ID = 0
		item.CourseID = newCourseId

		if item.ActivityDetail != nil {
			item.ActivityDetail.ID = 0
		}
		if item.TestDetail != nil {
			item.TestDetail.ID = 0
			item.TestDetail.TestTemplateID = templateTranslationMap[item.TestDetail.TestTemplateID]
		}
		if item.GroupDetail != nil {
			item.GroupDetail.ID = 0
		}

		if item.ParentID != nil {
			newParentId := itemTranslationMap[*item.ParentID]
			item.ParentID = &newParentId
		}

		if err := dbRef.Save(&item).Error; err != nil {
			return nil, &common.ErrorResponse{
				Code:    500,
				Message: "Failed to insert item",
			}
		}
		itemTranslationMap[oldItemId] = item.ID
	}

	return itemTranslationMap, nil
}

func CloneUsers(dbRef *gorm.DB, sourceCourseID uint, newCourseId uint) ([]uint, *common.ErrorResponse) {
	var touchedUsers []uint
	// Clone only garant
	var users []*models.CourseUser
	if err := dbRef.
		Where("course_id = ?", sourceCourseID).
		Where("roles like ?", "%"+enums.CourseUserRoleGarant+"%").
		Find(&users).Error; err != nil {
		return nil, &common.ErrorResponse{
			Code:    500,
			Message: "Failed to get course user",
		}
	}

	for _, user := range users {
		touchedUsers = append(touchedUsers, user.UserID)
		user.ID = 0
		user.CourseID = newCourseId

		if err := dbRef.Save(&user).Error; err != nil {
			return nil, &common.ErrorResponse{
				Code:    500,
				Message: "Failed to insert user",
			}
		}
	}
	return touchedUsers, nil
}
