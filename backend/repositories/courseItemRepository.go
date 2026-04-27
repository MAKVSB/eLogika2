package repositories

import (
	"strconv"
	"strings"

	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"gorm.io/gorm"
)

type CourseItemRepositoryI interface {
	GetCourseItemByID(
		dbRef *gorm.DB,
		courseID uint,
		courseItemID uint,
		userID uint,
		filters *(func(*gorm.DB) *gorm.DB),
		full bool,
		version *uint,
	) (*models.CourseItem, *common.ErrorResponse)
	ListCourseItems(
		dbRef *gorm.DB,
		courseID uint,
		userID uint,
		filters *(func(*gorm.DB) *gorm.DB),
		full bool,
		searchParams *common.SearchRequest,
		recursive bool,
		parentSearch string,
		studyForm string,
	) ([]*models.CourseItem, int64, *common.ErrorResponse)
	FindRootItemID(
		dbRef *gorm.DB,
		courseID uint,
		courseItemID uint,
	) (uint, *common.ErrorResponse)
	LoadTree(
		dbRef *gorm.DB,
		courseID uint,
		rootCourseItemID uint,
		rootFilters *(func(*gorm.DB) *gorm.DB),
		childFilters *(func(*gorm.DB) *gorm.DB),
	) (*models.CourseItem, *common.ErrorResponse)
	LoadParentTree(
		dbRef *gorm.DB,
		courseID uint,
		rootCourseItemID uint,
		rootFilters *(func(*gorm.DB) *gorm.DB),
		childFilters *(func(*gorm.DB) *gorm.DB),
	) (*models.CourseItem, *common.ErrorResponse)
	LoadTreeCourse(
		dbRef *gorm.DB,
		courseId uint,
		rootFilters *(func(*gorm.DB) *gorm.DB),
		childFilters *(func(*gorm.DB) *gorm.DB),
	) (*models.CourseItem, *common.ErrorResponse)
}

type courseItemRepository struct{}

func NewCourseItemRepository() CourseItemRepositoryI {
	return &courseItemRepository{}
}

func (r *courseItemRepository) GetCourseItemByID(
	dbRef *gorm.DB,
	courseID uint,
	courseItemID uint,
	userID uint,
	filters *(func(*gorm.DB) *gorm.DB),
	full bool,
	version *uint,
) (*models.CourseItem, *common.ErrorResponse) {
	query := dbRef.
		Where("course_id = ?", courseID)

	if filters != nil {
		query = (*filters)(query)
	}

	if full {
		query = query.Preload("ActivityDetail").
			Preload("ActivityDetail.DescriptionFiles").
			Preload("ActivityDetail.ExpectedResultFiles").
			Preload("TestDetail").
			Preload("GroupDetail").
			Preload("Children").
			Preload("Terms").
			Preload("Parent")
	}

	var courseItem *models.CourseItem
	if err := query.
		First(&courseItem, courseItemID).Error; err != nil {
		return nil, &common.ErrorResponse{
			Code:    404,
			Message: "Failed to fetch courseItem",
			Details: err.Error(),
		}
	}

	if version != nil {
		if courseItem.Version != *version {
			return nil, &common.ErrorResponse{
				Code:    409,
				Message: "Version mismatched",
				Details: strconv.Itoa(int(*version)) + " " + strconv.Itoa(int(courseItem.Version)),
			}
		}
	}

	return courseItem, nil
}

func (r *courseItemRepository) ListCourseItems(
	dbRef *gorm.DB,
	courseID uint,
	userID uint,
	filters *(func(*gorm.DB) *gorm.DB),
	full bool,
	searchParams *common.SearchRequest,
	recursive bool,
	parentSearch string,
	studyForm string,
) ([]*models.CourseItem, int64, *common.ErrorResponse) {
	var err *common.ErrorResponse
	query := dbRef.
		Model(&models.CourseItem{}).
		Where("course_id = ?", courseID)

	if parentSearch != "" {
		if parentSearch != "NULL" {
			query = query.Where("parent_id = ?", parentSearch)
		} else {
			query = query.Where("parent_id IS NULL")
		}
	}

	if studyForm != "" {
		query = query.Where("study_form = ?", studyForm)
	}

	if filters != nil {
		query = (*filters)(query)
	}

	if full {
		query = query.Preload("ActivityDetail").
			Preload("TestDetail").
			Preload("GroupDetail").
			Preload("Terms").
			Preload("Parent").
			Preload("Results")
		if recursive {
			query = query.Preload("Children").Preload("Children.Children").Preload("Children.Children.Children")
		} else {
			query = query.Preload("Children")
		}
	} else {
		if recursive {
			query = query.Preload("Children").Preload("Children.Children").Preload("Children.Children.Children")
		}
	}

	// Apply filters, sorting, pagination
	if searchParams != nil {
		query, err = models.CourseItem{}.ApplyFilters(query, searchParams.ColumnFilters, models.CourseItem{}, map[string]interface{}{})
		if err != nil {
			return nil, 0, err
		}
		query = models.CourseItem{}.ApplySorting(query, searchParams.Sorting, "id ASC")
	}
	totalCount := models.CourseItem{}.GetCount(query) // Gets count before pagination
	if searchParams != nil {
		query = models.CourseItem{}.ApplyPagination(query, searchParams.Pagination)
	}

	var courseItems []*models.CourseItem
	if err := query.
		Find(&courseItems).Error; err != nil {
		return nil, 0, &common.ErrorResponse{
			Code:    404,
			Message: "Failed to fetch courseItem",
			Details: err.Error(),
		}
	}

	return courseItems, totalCount, nil
}

func (r *courseItemRepository) FindRootItemID(
	dbRef *gorm.DB,
	courseID uint,
	courseItemID uint,
) (uint, *common.ErrorResponse) {
	parentCourseItemID := courseItemID

	for {
		var courseItem models.CourseItem
		if err := dbRef.
			Where("course_id = ?", courseID).
			First(&courseItem, parentCourseItemID).Error; err != nil {
			return 0, &common.ErrorResponse{
				Code:    404,
				Message: "Failed to fetch root courseItem",
				Details: err.Error(),
			}
		}

		if courseItem.ParentID == nil {
			return courseItem.ID, nil
		} else {
			parentCourseItemID = *courseItem.ParentID
		}
	}
}

func (r *courseItemRepository) LoadTree(
	dbRef *gorm.DB,
	courseID uint,
	rootCourseItemID uint,
	rootFilters *(func(*gorm.DB) *gorm.DB),
	childFilters *(func(*gorm.DB) *gorm.DB),
) (*models.CourseItem, *common.ErrorResponse) {
	query := dbRef.
		Where("course_id = ?", courseID).
		Joins("ActivityDetail").
		Joins("GroupDetail").
		Joins("TestDetail")

	if rootFilters != nil {
		query = (*rootFilters)(query)
	}

	if childFilters != nil {
		query = (*childFilters)(query)
	}

	for i := range initializers.GlobalAppConfig.MAX_COURSEITEM_TREE_DEPTH {
		path := strings.Repeat("Children.", i+1)

		query = query.Preload(path[:len(path)-1], func(db *gorm.DB) *gorm.DB {
			if childFilters != nil {
				db = (*childFilters)(db)
			}
			return db.
				Joins("ActivityDetail").
				Joins("GroupDetail").
				Joins("TestDetail")
		})
	}

	var courseItem *models.CourseItem
	if err := query.
		First(&courseItem, rootCourseItemID).Error; err != nil {
		return nil, &common.ErrorResponse{
			Code:    404,
			Message: "Failed to fetch courseItem",
			Details: err.Error(),
		}
	}

	return courseItem, nil
}

func (r *courseItemRepository) LoadParentTree(
	dbRef *gorm.DB,
	courseID uint,
	rootCourseItemID uint,
	rootFilters *(func(*gorm.DB) *gorm.DB),
	childFilters *(func(*gorm.DB) *gorm.DB),
) (*models.CourseItem, *common.ErrorResponse) {
	query := dbRef.
		Where("course_id = ?", courseID).
		Joins("ActivityDetail").
		Joins("GroupDetail").
		Joins("TestDetail")

	if rootFilters != nil {
		query = (*rootFilters)(query)
	}

	if childFilters != nil {
		query = (*childFilters)(query)
	}

	for i := range initializers.GlobalAppConfig.MAX_COURSEITEM_TREE_DEPTH {
		path := strings.Repeat("Parent.", i+1)

		query = query.Preload(path[:len(path)-1], func(db *gorm.DB) *gorm.DB {
			if childFilters != nil {
				db = (*childFilters)(db)
			}
			return db.
				Joins("ActivityDetail").
				Joins("GroupDetail").
				Joins("TestDetail")
		})
	}

	var courseItem *models.CourseItem
	if err := query.
		First(&courseItem, rootCourseItemID).Error; err != nil {
		return nil, &common.ErrorResponse{
			Code:    404,
			Message: "Failed to fetch courseItem",
			Details: err.Error(),
		}
	}

	return courseItem, nil
}

func (r *courseItemRepository) LoadTreeCourse(
	dbRef *gorm.DB,
	courseId uint,
	rootFilters *(func(*gorm.DB) *gorm.DB),
	childFilters *(func(*gorm.DB) *gorm.DB),
) (*models.CourseItem, *common.ErrorResponse) {
	query := dbRef.
		Where("course_id = ?", courseId).
		Where("parent_id IS NULL").
		Joins("ActivityDetail").
		Joins("GroupDetail").
		Joins("TestDetail")

	if rootFilters != nil {
		query = (*rootFilters)(query)
	}

	if childFilters != nil {
		query = (*childFilters)(query)
	}

	for i := range initializers.GlobalAppConfig.MAX_COURSEITEM_TREE_DEPTH {
		path := strings.Repeat("Children.", i+1)

		query = query.Preload(path[:len(path)-1], func(db *gorm.DB) *gorm.DB {
			if childFilters != nil {
				db = (*childFilters)(db)
			}
			return db.
				Joins("ActivityDetail").
				Joins("GroupDetail").
				Joins("TestDetail")
		})
	}

	var courseTree []*models.CourseItem
	if err := query.
		Find(&courseTree).Error; err != nil {
		return nil, &common.ErrorResponse{
			Code:    404,
			Message: "Failed to fetch courseItem",
			Details: err.Error(),
		}
	}

	var course *models.Course
	if err := dbRef.
		Find(&course).Error; err != nil {
		return nil, &common.ErrorResponse{
			Code:    404,
			Message: "Failed to fetch course",
			Details: err.Error(),
		}
	}

	return &models.CourseItem{
		ID:                0,
		Name:              "ROOT",
		Type:              enums.CourseItemTypeGroup,
		PointsMin:         uint(course.PointsMin), // TODO course min
		PointsMax:         uint(course.PointsMax), // TODO course max
		Mandatory:         true,
		AllowNegative:     false,
		EvaluateByAttempt: enums.EvaluateByAttemptLast,
		IncludeInResults:  true,
		ParentID:          nil,
		CourseID:          courseId,
		GroupDetail: &models.CourseItemGroup{
			ID:        0,
			Choice:    false,
			ChooseMin: 0,
			ChooseMax: 0,
		},
		Children: courseTree,
	}, nil
}
