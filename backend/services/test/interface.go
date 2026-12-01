package services_test

import (
	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/modules/tests/helpers"
	"gorm.io/gorm"
)

type TestServiceI interface {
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
	AssignMaxPointsPerQuestion(test *models.Test, maxPoints uint)
	RecalculateCourseItemTests(
		dbRef *gorm.DB,
		courseItem *models.CourseItem,
		tutorId *uint,
	) ([]InstanceEvaluationChange, *common.ErrorResponse)
	EvaluateInstance(dbRef *gorm.DB, testInstanceId uint, tutorId *uint, forced bool) (*models.TestInstance, float64, *common.ErrorResponse)
	EvaluateInstanceQuestion(iq *models.TestInstanceQuestion, block *models.TestBlock) int
	GenerateTestUsers(
		dbRef *gorm.DB,
		courseId uint,
		templateId uint,
		courseItemId uint,
		termId uint,
		skipUsersWithInstance bool,
		generateAll bool,
		generateSelected []uint,
		generatingByUserID uint,
		forceUnique bool,
		form enums.TestInstanceFormEnum,
	) *common.ErrorResponse
	GenerateTestMulti(
		dbRef *gorm.DB,
		courseId uint,
		templateId uint,
		termId uint,
		generatingByUserID uint,
		generatingForUser string,
		courseItemId uint,
		count int,
		forceUnique bool,
	) *common.ErrorResponse
	GenerateTestSingle(
		dbRef *gorm.DB,
		courseId uint,
		templateId uint,
		termId uint,
		generatingByUserID uint,
		generatingForUser string,
		courseItemId uint,
	) (uint, *common.ErrorResponse)
	generateTest(
		dbRef *gorm.DB,
		template *models.Template,
		generatorCache *helpers.GeneratorCache,
		courseId uint,
		courseItem *models.CourseItem,
		termId uint,
		generatingByUserID uint,
		generatingForUser string,
		group string,
		forceUnique bool,
	) (uint, *common.ErrorResponse)
	GetTestInstanceByID(
		dbRef *gorm.DB,
		courseID uint,
		testInstanceID uint,
		userID uint,
		userRole enums.CourseUserRoleEnum,
		filters *(func(*gorm.DB) *gorm.DB),
		full bool,
		isTutor bool,
		courseItemID *uint,
		participantID *uint,
	) (*models.TestInstance, *common.ErrorResponse)
	GetStudentOnlineInstances(
		dbRef *gorm.DB,
		studentId uint,
	) ([]*models.TestInstance, *common.ErrorResponse)
	CheckAnotherInstanceNotRunning(
		dbRef *gorm.DB,
		courseItemId uint,
		studentId uint,
	) (bool, *common.ErrorResponse)
	ListPractiseTests(
		dbRef *gorm.DB,
		courseId uint,
		studentId uint,
	) ([]*models.CourseItem, *common.ErrorResponse)
	ListTests(
		dbRef *gorm.DB,
		courseID uint,
		courseItemID uint,
		termID *uint,
		userID uint,
		userRole enums.CourseUserRoleEnum,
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
		userRole enums.CourseUserRoleEnum,
		filters *(func(*gorm.DB) *gorm.DB),
		full bool,
		searchParams *common.SearchRequest,
	) ([]*models.TestInstance, int64, *common.ErrorResponse)
	UpdateTestQuestion(
		dbRef *gorm.DB,
		testInstance *models.TestInstance,
		answerData *TestInstanceQuestionUpdateRequest,
		userId uint,
		isTutor bool,
	) *common.ErrorResponse
	FinishActiveTests()
	ExpireReadyTests()
}
