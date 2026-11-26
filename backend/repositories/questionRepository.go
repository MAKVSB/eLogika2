package repositories

import (
	"strconv"

	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common"
	"gorm.io/gorm"
)

type QuestionRepositoryI interface {
	GetQuestionByID(
		dbRef *gorm.DB,
		courseID uint,
		questionID uint,
		userID uint,
		filters *(func(*gorm.DB) *gorm.DB),
		full bool,
		version *uint,
		canUnlinked bool,
	) (*models.Question, *common.ErrorResponse)
	GetQuestionVersions(
		dbRef *gorm.DB,
		courseID uint,
		questionGroupID uint,
	) ([]*models.QuestionVersion, *common.ErrorResponse)
	GetMaxVersion(
		dbRef *gorm.DB,
		questionGroupID uint,
	) (uint, *common.ErrorResponse)
	SyncSteps(
		dbRef *gorm.DB,
		question *models.Question,
		categoryId *uint,
		newSteps []uint,
	) (*models.Question, *common.ErrorResponse)
	IsAnswerUsedByTest(
		dbRef *gorm.DB,
		answerId uint,
	) (bool, *common.ErrorResponse)
	ListQuestions(
		dbRef *gorm.DB,
		courseID uint,
		userID uint,
		filters *(func(*gorm.DB) *gorm.DB),
		full bool,
		searchParams *common.SearchRequest,
	) ([]*models.Question, int64, *common.ErrorResponse)
	GetQuestionChecks(
		dbRef *gorm.DB,
		questionId uint,
	) ([]*models.QuestionCheck, *common.ErrorResponse)
}

type questionRepository struct{}

func NewQuestionRepository() QuestionRepositoryI {
	return &questionRepository{}
}

func (r *questionRepository) GetQuestionByID(
	dbRef *gorm.DB,
	courseID uint,
	questionID uint,
	userID uint,
	filters *(func(*gorm.DB) *gorm.DB),
	full bool,
	version *uint,
	canUnlinked bool,
) (*models.Question, *common.ErrorResponse) {
	query := dbRef

	if canUnlinked {
		query = query.Unscoped()
	}
	query = query.InnerJoins("CourseLink", dbRef.Where("CourseLink.course_id = ?", courseID))

	if filters != nil {
		query = (*filters)(query)
	}

	if full {
		query = query.
			Preload("ContentFiles").
			Preload("CourseLink.Steps").
			InnerJoins("CreatedBy").
			Preload("CheckedBy").
			Preload("CheckedBy.User").
			Preload("Answers", func(db *gorm.DB) *gorm.DB {
				return db.Where("question_answers.deleted_at IS NULL")
			}).
			Preload("Answers.Answer").
			Preload("Answers.Answer.ContentFiles")
	}

	var question *models.Question
	if err := query.
		First(&question, questionID).Error; err != nil {
		return nil, &common.ErrorResponse{
			Code:    404,
			Message: "Failed to fetch question",
			Details: err.Error(),
		}
	}

	if version != nil {
		if question.Version != *version {
			return nil, &common.ErrorResponse{
				Code:    409,
				Message: "Version mismatched",
				Details: strconv.Itoa(int(*version)) + " " + strconv.Itoa(int(question.Version)),
			}
		}
	}

	if canUnlinked && question.DeletedAt.Valid {
		return nil, &common.ErrorResponse{
			Code:    404,
			Message: "Item not found",
		}
	}

	return question, nil
}

func (r *questionRepository) GetQuestionVersions(
	dbRef *gorm.DB,
	courseID uint,
	questionGroupID uint,
) ([]*models.QuestionVersion, *common.ErrorResponse) {
	query := dbRef.Unscoped().
		InnerJoins("CourseLink", initializers.DB.Where("CourseLink.course_id = ?", courseID)).
		InnerJoins("CreatedBy").
		Where("question_group_id = ?", questionGroupID)

	var versions []*models.QuestionVersion
	if err := query.
		Find(&versions).Error; err != nil {
		return nil, &common.ErrorResponse{
			Code:    404,
			Message: "Failed to fetch question",
			Details: err.Error(),
		}
	}

	return versions, nil
}

func (r *questionRepository) GetMaxVersion(
	dbRef *gorm.DB,
	questionGroupID uint,
) (uint, *common.ErrorResponse) {
	var maxVersion uint
	if err := dbRef.
		Raw("SELECT MAX(version) FROM questions WHERE question_group_id = ?", questionGroupID).
		Scan(&maxVersion).Error; err != nil {
		return 0, &common.ErrorResponse{
			Code:    500,
			Message: "Failed to get max version",
			Details: err.Error(),
		}
	}
	return maxVersion, nil
}

func (r *questionRepository) SyncSteps(
	dbRef *gorm.DB,
	question *models.Question,
	categoryId *uint,
	newSteps []uint,
) (*models.Question, *common.ErrorResponse) {
	if err := dbRef.
		Model(&models.Step{}).
		Where("id IN ? AND category_id = ?", newSteps, categoryId).
		Find(&question.CourseLink.Steps).Error; err != nil {
		return nil, &common.ErrorResponse{
			Code:    500,
			Message: "Failed to load steps",
		}
	}

	if err := dbRef.
		Model(&question.CourseLink).
		Association("Steps").
		Replace(&question.CourseLink.Steps); err != nil {
		return nil, &common.ErrorResponse{
			Code:    500,
			Message: "Failed to update steps",
		}
	}

	return question, nil
}

func (r *questionRepository) IsAnswerUsedByTest(
	dbRef *gorm.DB,
	answerId uint,
) (bool, *common.ErrorResponse) {
	var isUsed uint
	if err := dbRef.
		Raw("SELECT 1 FROM test_question_answers WHERE answer_id = ?", answerId).
		Scan(&isUsed).Error; err != nil {
		return isUsed != 0, &common.ErrorResponse{
			Code:    500,
			Message: "Failed to get max version",
			Details: err.Error(),
		}
	}
	return isUsed != 0, nil
}

func (r *questionRepository) ListQuestions(
	dbRef *gorm.DB,
	courseID uint,
	userID uint,
	filters *(func(*gorm.DB) *gorm.DB),
	full bool,
	searchParams *common.SearchRequest,
) ([]*models.Question, int64, *common.ErrorResponse) {
	courseLinkQuery := dbRef.
		Where("CourseLink.course_id = ?", courseID)

	// Apply filters to innerobjects
	courseLinkQuery, err := models.CourseQuestion{}.ApplyFilters(courseLinkQuery, searchParams.ColumnFilters, models.CourseQuestion{}, map[string]interface{}{}, "CourseLink.")
	if err != nil {
		return nil, 0, err
	}

	query := dbRef.
		Model(&models.Question{}).
		InnerJoins("CourseLink", courseLinkQuery).
		InnerJoins("CreatedBy").
		InnerJoins("UpdatedBy").
		Preload("CheckedBy").
		Preload("CheckedBy.User")

	if filters != nil {
		query = (*filters)(query)
	}

	if full {
		query = query.
			Preload("CourseLink.Steps").
			Preload("Answers").
			Preload("Answers.Answer")
	}

	// Apply filters, sorting, pagination
	if searchParams != nil {
		query, err = models.Question{}.ApplyFilters(query, searchParams.ColumnFilters, models.Question{}, map[string]interface{}{
			"userID": userID,
		})
		if err != nil {
			return nil, 0, err
		}
		query = models.Question{}.ApplySorting(query, searchParams.Sorting, "id ASC")
	}
	totalCount := models.Question{}.GetCount(query) // Gets count before pagination
	if searchParams != nil {
		query = models.Question{}.ApplyPagination(query, searchParams.Pagination)
	}

	var questions []*models.Question
	if err := query.
		Find(&questions).Error; err != nil {
		return nil, 0, &common.ErrorResponse{
			Code:    404,
			Message: "Failed to fetch question",
			Details: err.Error(),
		}
	}

	return questions, totalCount, nil
}

func (r *questionRepository) GetQuestionChecks(
	dbRef *gorm.DB,
	questionId uint,
) ([]*models.QuestionCheck, *common.ErrorResponse) {
	var questionChecks []*models.QuestionCheck
	if err := dbRef.
		Preload("User").
		Where("question_id = ?", questionId).
		Find(&questionChecks).Error; err != nil {
		return nil, &common.ErrorResponse{
			Code:    500,
			Message: "Failed to read updated data",
		}
	}

	return questionChecks, nil
}
