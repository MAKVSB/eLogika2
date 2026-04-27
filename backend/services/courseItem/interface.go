package services_course_item

import (
	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"gorm.io/gorm"
)

type CourseItemServiceI interface {
	GetCourseItemByID(
		dbRef *gorm.DB,
		courseId uint,
		courseItemId uint,
		userId uint,
		userRole enums.CourseUserRoleEnum,
		filters *(func(*gorm.DB) *gorm.DB),
		full bool,
		version *uint,
	) (*models.CourseItem, *common.ErrorResponse)
	ListCourseItems(
		dbRef *gorm.DB,
		courseId uint,
		userId uint,
		userRole enums.CourseUserRoleEnum,
		filters *(func(*gorm.DB) *gorm.DB),
		full bool,
		searchParams *common.SearchRequest,
		recursive bool,
		parentSearch string,
		studyForm string,
	) ([]*models.CourseItem, int64, *common.ErrorResponse)
	LoadTree(
		dbRef *gorm.DB,
		courseId uint,
		rootCourseItemID uint,
		userId uint,
		userRole enums.CourseUserRoleEnum,
		rootFilters *(func(*gorm.DB) *gorm.DB),
		childFilters *(func(*gorm.DB) *gorm.DB),
	) (*models.CourseItem, *common.ErrorResponse)
	LoadParentTree(
		dbRef *gorm.DB,
		courseId uint,
		rootCourseItemID uint,
		userId uint,
		userRole enums.CourseUserRoleEnum,
		rootFilters *(func(*gorm.DB) *gorm.DB),
		childFilters *(func(*gorm.DB) *gorm.DB),
	) (*models.CourseItem, *common.ErrorResponse)
	LoadTreeCourse(
		dbRef *gorm.DB,
		courseId uint,
		userId uint,
		userRole enums.CourseUserRoleEnum,
		rootFilters *(func(*gorm.DB) *gorm.DB),
		childFilters *(func(*gorm.DB) *gorm.DB),
	) (*models.CourseItem, *common.ErrorResponse)
	FindInTree(
		tree *models.CourseItem,
		searchedItemID uint,
	) *models.CourseItem
	RoleBasedFilter(
		dbRef *gorm.DB,
		courseId uint,
		userRole enums.CourseUserRoleEnum,
		userId uint,
	) (*func(*gorm.DB) *gorm.DB, *common.ErrorResponse)
	GetAttemptsLeft(
		dbRef *gorm.DB,
		courseId uint,
		courseItemId uint,
		studentId uint,
		term *models.Term,
	) (int, error, *common.ErrorResponse)
	ViewResults(
		dbRef *gorm.DB,
		courseId uint,
		studentId uint,
		courseItemId *uint,
		userId uint,
		userRole enums.CourseUserRoleEnum,
	) (*CourseItemResult, *common.ErrorResponse)
	RepickAllResults(
		dbRef *gorm.DB,
		courseId uint,
		userId uint,
	) *common.ErrorResponse
	PickResults(
		dbRef *gorm.DB,
		courseId uint,
		studentId uint,
		termId *uint,
		courseItemId *uint,
	) (*CourseItemResult, *common.ErrorResponse)
}
