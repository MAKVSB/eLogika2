package repositories

import (
	"strconv"

	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/categories/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"gorm.io/gorm"
)

type CategoryRepositoryI interface {
	GetCategoryByID(
		dbRef *gorm.DB,
		courseId uint,
		categoryID uint,
		version *uint,
	) (*models.Category, *common.ErrorResponse)
	ListCategories(
		dbRef *gorm.DB,
		courseID uint,
		filters *(func(*gorm.DB) *gorm.DB),
		full bool,
		searchParams *common.SearchRequest,
	) ([]*models.Category, int64, *common.ErrorResponse)
	IsStepUsed(
		dbRef *gorm.DB,
		stepId uint,
	) (bool, *common.ErrorResponse)
	SyncSteps(
		dbRef *gorm.DB,
		category *models.Category,
		newSteps []dtos.StepDTO,
	) (uint, *common.ErrorResponse)
}

type categoryRepository struct{}

func NewCategoryRepository() CategoryRepositoryI {
	return &categoryRepository{}
}

func (r *categoryRepository) GetCategoryByID(
	dbRef *gorm.DB,
	courseId uint,
	categoryID uint,
	version *uint,
) (*models.Category, *common.ErrorResponse) {
	var category *models.Category
	if err := dbRef.
		Preload("Steps").
		Preload("Chapter").
		Where("id = ?", categoryID).
		Where("course_id = ?", courseId).
		Find(&category).Error; err != nil {
		return nil, &common.ErrorResponse{
			Code:    401,
			Message: "Failed to load category",
		}
	}

	if version != nil {
		if category.Version != *version {
			return nil, &common.ErrorResponse{
				Code:    409,
				Message: "Version mismatched",
				Details: strconv.Itoa(int(*version)) + " " + strconv.Itoa(int(category.Version)),
			}
		}
	}

	return category, nil
}

func (r *categoryRepository) ListCategories(
	dbRef *gorm.DB,
	courseID uint,
	filters *(func(*gorm.DB) *gorm.DB),
	full bool,
	searchParams *common.SearchRequest,
) ([]*models.Category, int64, *common.ErrorResponse) {
	var err *common.ErrorResponse
	query := dbRef.
		Model(models.Category{}).
		Where("course_id = ?", courseID).
		Preload("Steps").
		Preload("Chapter")

	if filters != nil {
		query = (*filters)(query)
	}

	// Apply filters, sorting, pagination
	if searchParams != nil {
		query, err = models.Question{}.ApplyFilters(query, searchParams.ColumnFilters, models.Question{}, map[string]interface{}{})
		if err != nil {
			return nil, 0, err
		}
		query = models.Question{}.ApplySorting(query, searchParams.Sorting, "id DESC")
	}
	totalCount := models.Question{}.GetCount(query) // Gets count before pagination
	if searchParams != nil {
		query = models.Question{}.ApplyPagination(query, searchParams.Pagination)
	}

	var categories []*models.Category
	if err := query.
		Find(&categories).Error; err != nil {
		return nil, 0, &common.ErrorResponse{
			Code:    404,
			Message: "Failed to fetch category",
			Details: err.Error(),
		}
	}

	return categories, totalCount, nil
}

func (r *categoryRepository) IsStepUsed(
	dbRef *gorm.DB,
	stepId uint,
) (bool, *common.ErrorResponse) {
	var usedCount int64
	if err := dbRef.
		Model(&models.CourseQuestion{}).
		Preload("steps", func(db *gorm.DB) *gorm.DB {
			return db.Where("step_id = ?", stepId)
		}).
		Count(&usedCount).Error; err != nil {
		return false, &common.ErrorResponse{
			Code:    500,
			Message: "Failed to get number of step uses",
			Details: err.Error(),
		}
	}

	if usedCount != 0 {
		return true, nil
	}
	return false, nil
}

func (r *categoryRepository) SyncSteps(
	dbRef *gorm.DB,
	category *models.Category,
	newSteps []dtos.StepDTO,
) (uint, *common.ErrorResponse) {
	difficulties := make(map[uint]uint)

	for _, step := range newSteps {
		if step.Deleted {
			if step.ID != 0 {
				IsStepUsed, err := r.IsStepUsed(dbRef, step.ID)
				if err != nil {
					return 0, err
				}
				if IsStepUsed {
					return 0, &common.ErrorResponse{
						Code:    409,
						Message: "Cannot delete step",
						Details: "Step is used",
					}
				}

				if err := dbRef.Delete(&models.Step{}, step.ID).Error; err != nil {
					return 0, &common.ErrorResponse{
						Code:    500,
						Message: "Failed to delete answer",
					}
				}
			}
		} else {
			var stepData models.Step
			if step.ID == 0 {
				stepData = models.Step{
					ID:         0,
					Name:       step.Name,
					Difficulty: step.Difficulty,
					CategoryID: category.ID,
				}
			} else {
				if err := dbRef.First(&stepData, step.ID).Error; err != nil {
					return 0, &common.ErrorResponse{
						Code:    404,
						Message: "Failed to load answer",
					}
				}
				stepData.Name = step.Name
				stepData.Difficulty = step.Difficulty
			}

			difficulties[step.Difficulty]++

			if err := dbRef.Save(&stepData).Error; err != nil {
				return 0, &common.ErrorResponse{
					Code:    500,
					Message: "Failed to create or update answer",
					Details: step,
				}
			}
		}
	}

	maxDifficulty := uint(0)
	for diff, diff_count := range difficulties {
		maxDifficulty += diff + diff_count
	}

	category.MaxDifficulty = maxDifficulty
	if err := dbRef.Model(category).Update("max_difficulty", maxDifficulty).Error; err != nil {
		return 0, &common.ErrorResponse{
			Code:    500,
			Message: "Failed to update category difficulty",
		}
	}

	return maxDifficulty, nil
}
