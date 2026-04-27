package repositories

import (
	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"gorm.io/gorm"
)

type TestRepositoryI interface {
	GetTestByID(
		transaction *gorm.DB,
		courseID uint,
		testID uint,
		userID uint,
		filters *(func(*gorm.DB) *gorm.DB),
		full bool,
	) (*models.Test, *common.ErrorResponse)
	GetTestInstanceByID(
		dbRef *gorm.DB,
		testInstanceID uint,
		userID uint,
		filters *(func(*gorm.DB) *gorm.DB),
		full bool,
		isTutor bool,
		courseItemID *uint,
		participantID *uint,
	) (*models.TestInstance, *common.ErrorResponse)
	ListTests(
		dbRef *gorm.DB,
		courseID uint,
		courseItemID uint,
		termID *uint,
		userID uint,
		filters *(func(*gorm.DB) *gorm.DB),
		full bool,
		searchParams *common.SearchRequest,
	) ([]*models.Test, int64, *common.ErrorResponse)
	ListTestInstances(
		dbRef *gorm.DB,
		courseItemID uint,
		termID *uint,
		testID uint,
		userID uint,
		filters *(func(*gorm.DB) *gorm.DB),
		full bool,
		searchParams *common.SearchRequest,
	) ([]*models.TestInstance, int64, *common.ErrorResponse)
	CheckNoInstanceActive(
		dbRef *gorm.DB,
		courseItemId uint,
		userId uint,
	) *common.ErrorResponse
	CheckNoInstanceReady(
		dbRef *gorm.DB,
		courseItemId uint,
		userId uint,
	) *common.ErrorResponse
}

type testRepository struct{}

func NewTestRepository() TestRepositoryI {
	return &testRepository{}
}

func (r *testRepository) GetTestByID(
	transaction *gorm.DB,
	courseID uint,
	testID uint,
	userID uint,
	filters *(func(*gorm.DB) *gorm.DB),
	full bool,
) (*models.Test, *common.ErrorResponse) {
	query := transaction

	if filters != nil {
		query = (*filters)(query)
	}

	if full {
		query = query.
			Preload("CourseItem").
			Preload("Term").
			Preload("CreatedBy").
			Preload("Blocks").
			Preload("Questions").
			Preload("Instances")
	}

	var test *models.Test
	if err := query.
		First(&test, testID).Error; err != nil {
		transaction.Rollback()
		return nil, &common.ErrorResponse{
			Code:    404,
			Message: "Failed to fetch test",
			Details: err.Error(),
		}
	}

	return test, nil
}

func (r *testRepository) GetTestInstanceByID(
	dbRef *gorm.DB,
	testInstanceID uint,
	userID uint,
	filters *(func(*gorm.DB) *gorm.DB),
	full bool,
	isTutor bool,
	courseItemID *uint,
	participantID *uint,
) (*models.TestInstance, *common.ErrorResponse) {
	if courseItemID == nil && participantID == nil {
		return nil, &common.ErrorResponse{
			Code:    500,
			Message: "Instance ownership must be check using CourseItem or Participant",
		}
	}

	query := dbRef

	if courseItemID != nil {
		query = query.Where("test_instances.course_item_id = ?", *courseItemID)
	}

	if participantID != nil {
		query = query.Where("participant_id = ?", *participantID)
	}

	if filters != nil {
		query = (*filters)(query)
	}

	if full {
		query = query.
			InnerJoins("Test").
			InnerJoins("Participant").
			InnerJoins("Term").
			InnerJoins("Result").
			InnerJoins("CourseItem").
			InnerJoins("CourseItem.TestDetail").
			Preload("Questions", func(db *gorm.DB) *gorm.DB {
				return db.
					Unscoped().
					Joins("TestQuestion", dbRef.Unscoped()).
					Joins("TestQuestion.Question", dbRef.Unscoped()).
					Preload("TestQuestion.Question.ContentFiles").
					Order("TestQuestion__order ASC")
			}).
			Preload("Questions.Answers", func(db *gorm.DB) *gorm.DB {
				return db.
					Unscoped().
					Joins("TestQuestionAnswer", dbRef.Unscoped()).
					Joins("TestQuestionAnswer.Answer", dbRef.Unscoped()).
					Preload("TestQuestionAnswer.Answer.ContentFiles").
					Preload("TestQuestionAnswer.Answer.ExplanationFiles").
					Order("TestQuestionAnswer__order ASC")
			}).
			Preload("RecognizerFiles", func(db *gorm.DB) *gorm.DB {
				return db.InnerJoins("File")
			})
	}

	var testInstance *models.TestInstance
	if err := query.
		First(&testInstance, testInstanceID).Error; err != nil {
		return nil, &common.ErrorResponse{
			Code:    404,
			Message: "Failed to fetch test",
			Details: err.Error(),
		}
	}
	if isTutor {
		for i, question := range testInstance.Questions {
			if question.TestQuestion.Question.QuestionFormat == enums.QuestionFormatOpen {
				var openAnswers []*models.Answer
				if err := dbRef.
					InnerJoins("Question", dbRef.Where("question_id = ?", question.TestQuestion.QuestionID)).
					Find(&openAnswers).Error; err != nil {
					return nil, &common.ErrorResponse{
						Code:    500,
						Message: "Failed to load open question data",
					}
				}
				testInstance.Questions[i].TestQuestion.OpenAnswers = openAnswers
			}
		}
	}

	return testInstance, nil
}

func (r *testRepository) ListTests(
	dbRef *gorm.DB,
	courseID uint,
	courseItemID uint,
	termID *uint,
	userID uint,
	filters *(func(*gorm.DB) *gorm.DB),
	full bool,
	searchParams *common.SearchRequest,
) ([]*models.Test, int64, *common.ErrorResponse) {
	var err *common.ErrorResponse
	query := dbRef.
		Model(&models.Test{}).
		InnerJoins("CreatedBy").
		InnerJoins("Term").
		Where("Tests.course_id = ?", courseID).
		Where("Tests.course_item_id = ?", courseItemID)

	if termID != nil && *termID != 0 {
		query = query.Where("term_id = ?", *termID)
	}

	if filters != nil {
		query = (*filters)(query)
	}

	if full {
	}

	// Apply filters, sorting, pagination
	if searchParams != nil {
		query, err = models.Test{}.ApplyFilters(query, searchParams.ColumnFilters, models.Test{}, map[string]interface{}{}, "")
		if err != nil {
			return nil, 0, err
		}
		query = models.Test{}.ApplySorting(query, searchParams.Sorting, "name ASC")
	}
	totalCount := models.Test{}.GetCount(query) // Gets count before pagination
	if searchParams != nil {
		query = models.Test{}.ApplyPagination(query, searchParams.Pagination)
	}

	var tests []*models.Test
	if err := query.
		Find(&tests).Error; err != nil {
		return nil, 0, &common.ErrorResponse{
			Code:    404,
			Message: "Failed to fetch tests",
			Details: err.Error(),
		}
	}

	return tests, totalCount, nil
}

func (r *testRepository) ListTestInstances(
	dbRef *gorm.DB,
	courseItemID uint,
	termID *uint,
	testID uint,
	userID uint,
	filters *(func(*gorm.DB) *gorm.DB),
	full bool,
	searchParams *common.SearchRequest,
) ([]*models.TestInstance, int64, *common.ErrorResponse) {
	var err *common.ErrorResponse
	query := dbRef.
		Model(&models.TestInstance{}).
		InnerJoins("Participant").
		InnerJoins("Result").
		Where("test_instances.course_item_id = ?", courseItemID).
		Where("test_id = ?", testID)

	if termID != nil && *termID != 0 {
		query = query.Where("term_id = ?", *termID)
	}

	if filters != nil {
		query = (*filters)(query)
	}

	if full {
	}

	// Apply filters, sorting, pagination
	if searchParams != nil {
		query, err = models.TestInstance{}.ApplyFilters(query, searchParams.ColumnFilters, models.TestInstance{}, map[string]interface{}{}, "")
		if err != nil {
			return nil, 0, err
		}
		query = models.TestInstance{}.ApplySorting(query, searchParams.Sorting, "")
	}
	totalCount := models.TestInstance{}.GetCount(query) // Gets count before pagination
	if searchParams != nil {
		query = models.TestInstance{}.ApplyPagination(query, searchParams.Pagination)
	}

	var tests []*models.TestInstance
	if err := query.
		Find(&tests).Error; err != nil {
		return nil, 0, &common.ErrorResponse{
			Code:    404,
			Message: "Failed to fetch tests",
			Details: err.Error(),
		}
	}

	return tests, totalCount, nil
}

func (r *testRepository) CheckNoInstanceActive(
	dbRef *gorm.DB,
	courseItemId uint,
	userId uint,
) *common.ErrorResponse {
	var runningUserInstances int64
	if err := dbRef.
		Where("course_item_id = ?", courseItemId).
		Where("participant_id = ?", userId).
		Where("state = ?", enums.TestInstanceStateActive).
		Count(&runningUserInstances).Error; err != nil {
		return &common.ErrorResponse{
			Code:    500,
			Message: "Failed to check for running instances",
			Details: err.Error(),
		}
	}

	if runningUserInstances == 0 {
		return nil
	} else {
		return &common.ErrorResponse{
			Code:    500,
			Message: "Another test instance is already running",
		}
	}
}

func (r *testRepository) CheckNoInstanceReady(
	dbRef *gorm.DB,
	courseItemId uint,
	userId uint,
) *common.ErrorResponse {
	var runningUserInstances int64
	if err := dbRef.
		Where("course_item_id = ?", courseItemId).
		Where("participant_id = ?", userId).
		Where("state = ?", enums.TestInstanceStateReady).
		Count(&runningUserInstances).Error; err != nil {
		return &common.ErrorResponse{
			Code:    500,
			Message: "Failed to check for running instances",
			Details: err.Error(),
		}
	}

	if runningUserInstances == 0 {
		return nil
	} else {
		return &common.ErrorResponse{
			Code:    500,
			Message: "Another test instance is already running",
		}
	}
}
