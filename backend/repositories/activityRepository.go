package repositories

import (
	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common"
	"gorm.io/gorm"
)

type ActivityRepositoryI interface {
	GetActivityInstanceByID(
		dbRef *gorm.DB,
		activityInstanceID uint,
		userID uint,
		filters *(func(*gorm.DB) *gorm.DB),
		full bool,
	) (*models.ActivityInstance, *common.ErrorResponse)
	ListActivityInstances(
		dbRef *gorm.DB,
		courseItemID uint,
		termID *uint,
		userID uint,
		filters *(func(*gorm.DB) *gorm.DB),
		full bool,
		searchParams *common.SearchRequest,
	) ([]*models.ActivityInstance, int64, *common.ErrorResponse)
}

type activityRepository struct{}

func NewActivityRepository() ActivityRepositoryI {
	return &activityRepository{}
}

func (r *activityRepository) GetActivityInstanceByID(
	dbRef *gorm.DB,
	activityInstanceID uint,
	userID uint,
	filters *(func(*gorm.DB) *gorm.DB),
	full bool,
) (*models.ActivityInstance, *common.ErrorResponse) {
	query := dbRef

	if filters != nil {
		query = (*filters)(query)
	}

	if full {
		query = query.
			InnerJoins("CourseItem").
			InnerJoins("CourseItem.ActivityDetail").
			InnerJoins("Result").
			InnerJoins("Term").
			Preload("ContentFiles")
	}

	var activityInstance *models.ActivityInstance
	if err := query.
		First(&activityInstance, activityInstanceID).Error; err != nil {
		return nil, &common.ErrorResponse{
			Code:    404,
			Message: "Failed to fetch activity",
			Details: err.Error(),
		}
	}

	return activityInstance, nil
}

func (r *activityRepository) ListActivityInstances(
	dbRef *gorm.DB,
	courseItemID uint,
	termID *uint,
	userID uint,
	filters *(func(*gorm.DB) *gorm.DB),
	full bool,
	searchParams *common.SearchRequest,
) ([]*models.ActivityInstance, int64, *common.ErrorResponse) {
	var err *common.ErrorResponse
	query := dbRef.
		Model(&models.ActivityInstance{}).
		InnerJoins("Participant").
		Where("course_item_id = ?", courseItemID)

	if termID != nil && *termID != 0 {
		query = query.Where("term_id = ?", *termID)
	}

	if filters != nil {
		query = (*filters)(query)
	}

	if full {
		query = query.
			Preload("Term").
			Preload("Result")
	}

	if searchParams != nil {
		// Apply filters, sorting, pagination
		query, err = models.ActivityInstance{}.ApplyFilters(query, searchParams.ColumnFilters, models.ActivityInstance{}, map[string]interface{}{}, "")
		if err != nil {
			return nil, 0, err
		}
		query = models.ActivityInstance{}.ApplySorting(query, searchParams.Sorting, "\"Participant\".\"family_name\"")
	}
	totalCount := models.ActivityInstance{}.GetCount(query) // Gets count before pagination
	if searchParams != nil {
		query = models.ActivityInstance{}.ApplyPagination(query, searchParams.Pagination)
	}

	var activitys []*models.ActivityInstance
	if err := query.
		Find(&activitys).Error; err != nil {
		return nil, 0, &common.ErrorResponse{
			Code:    404,
			Message: "Failed to fetch activitys",
			Details: err.Error(),
		}
	}

	return activitys, totalCount, nil
}
