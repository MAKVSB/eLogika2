package repositories

import (
	"errors"
	"strconv"
	"time"

	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"gorm.io/gorm"
)

type TermRepositoryI interface {
	GetTermByID(
		dbRef *gorm.DB,
		courseID uint,
		courseItemID uint,
		termID uint,
		userID uint,
		filters *(func(*gorm.DB) *gorm.DB),
		full bool,
		version *uint,
	) (*models.Term, *common.ErrorResponse)
	ListTerms(
		dbRef *gorm.DB,
		courseID uint,
		courseItemID uint,
		userID uint,
		filters *(func(*gorm.DB) *gorm.DB),
		full bool,
		searchParams *common.SearchRequest,
	) ([]*models.Term, int64, *common.ErrorResponse)
	ListJoinedStudents(
		dbRef *gorm.DB,
		termId uint,
		filters *(func(*gorm.DB) *gorm.DB),
		full bool,
		searchParams *common.SearchRequest,
		skipUsersWithInstance bool,
		showHistory bool,
	) ([]*models.UserTerm, int64, *common.ErrorResponse)
	ListJoinedStudentsResults(
		dbRef *gorm.DB,
		studentId uint,
		termId uint,
		filters *(func(*gorm.DB) *gorm.DB),
	) ([]*models.CourseItemResult, *common.ErrorResponse)
	ListJoinedTermsIDs(
		dbRef *gorm.DB,
		studentId uint,
	) ([]uint, *common.ErrorResponse)
	HasInstance(
		dbRef *gorm.DB,
		termId uint,
	) (bool, *common.ErrorResponse)
	GetJoinedStudents(
		dbRef *gorm.DB,
		termId uint,
		userId uint,
	) (*models.UserTerm, *common.ErrorResponse)
	GetJoinedActiveTerms(
		dbRef *gorm.DB,
		courseId uint,
		userId uint,
	) ([]*models.Term, *common.ErrorResponse)
	GetAvailableTerms(
		dbRef *gorm.DB,
		courseId uint,
		courseItemIds []uint,
		studentId uint,
		studyForm enums.StudyFormEnum,
	) ([]*models.Term, *common.ErrorResponse)
}

type termRepository struct{}

func NewTermRepository() TermRepositoryI {
	return &termRepository{}
}

func (r *termRepository) GetTermByID(
	dbRef *gorm.DB,
	courseID uint,
	courseItemID uint,
	termID uint,
	userID uint,
	filters *(func(*gorm.DB) *gorm.DB),
	full bool,
	version *uint,
) (*models.Term, *common.ErrorResponse) {
	query := dbRef.
		Where("course_id = ?", courseID).
		Where("course_item_id = ?", courseItemID)

	if filters != nil {
		query = (*filters)(query)
	}

	if full {
	}

	var term *models.Term
	if err := query.
		First(&term, termID).Error; err != nil {
		return nil, &common.ErrorResponse{
			Code:    404,
			Message: "Failed to fetch term",
			Details: err.Error(),
		}
	}

	if version != nil {
		if term.Version != *version {
			return nil, &common.ErrorResponse{
				Code:    409,
				Message: "Version mismatched",
				Details: strconv.Itoa(int(*version)) + " " + strconv.Itoa(int(term.Version)),
			}
		}
	}

	return term, nil
}

func (r *termRepository) ListTerms(
	dbRef *gorm.DB,
	courseID uint,
	courseItemID uint,
	userID uint,
	filters *(func(*gorm.DB) *gorm.DB),
	full bool,
	searchParams *common.SearchRequest,
) ([]*models.Term, int64, *common.ErrorResponse) {
	var err *common.ErrorResponse
	query := dbRef.
		Model(&models.Term{}).
		Where("course_id = ?", courseID).
		Where("course_item_id = ?", courseItemID).
		Preload("Students")

	if filters != nil {
		query = (*filters)(query)
	}

	if full {
	}

	// Apply filters, sorting, pagination
	if searchParams != nil {
		query, err = models.Term{}.ApplyFilters(query, searchParams.ColumnFilters, models.Term{}, map[string]interface{}{}, "")
		if err != nil {
			return nil, 0, err
		}
		query = models.Term{}.ApplySorting(query, searchParams.Sorting, "id ASC")
	}
	totalCount := models.Term{}.GetCount(query) // Gets count before pagination
	if searchParams != nil {
		query = models.Term{}.ApplyPagination(query, searchParams.Pagination)
	}
	var terms []*models.Term
	if err := query.
		Find(&terms).Error; err != nil {
		return nil, 0, &common.ErrorResponse{
			Code:    404,
			Message: "Failed to fetch term",
			Details: err.Error(),
		}
	}

	return terms, totalCount, nil
}

func (r *termRepository) ListJoinedStudents(
	dbRef *gorm.DB,
	termId uint,
	filters *(func(*gorm.DB) *gorm.DB),
	full bool,
	searchParams *common.SearchRequest,
	skipUsersWithInstance bool,
	showHistory bool,
) ([]*models.UserTerm, int64, *common.ErrorResponse) {
	query := dbRef.
		Model(&models.UserTerm{}).
		Joins("User").
		Where("user_terms.term_id = ?", termId)

	if filters != nil {
		query = (*filters)(query)
	}

	if skipUsersWithInstance {
		query = query.Joins("LEFT JOIN \"test_instances\" ti on ti.participant_id = \"User\".id and ti.term_id = ? and ti.deleted_at is null", termId).Where("ti.id is NULL")
	}

	if showHistory {
		query = query.Unscoped()
	}

	if full {
	}

	// Apply filters, sorting, pagination
	if searchParams != nil {
		var err *common.ErrorResponse
		query, err = models.UserTerm{}.ApplyFilters(query, searchParams.ColumnFilters, models.User{}, map[string]interface{}{}, "")
		if err != nil {
			return nil, 0, err
		}
		query = models.UserTerm{}.ApplySorting(query, searchParams.Sorting, "\"User\".\"family_name\" ASC")
	}
	totalCount := models.UserTerm{}.GetCount(query) // Gets count before pagination
	if searchParams != nil {
		query = models.UserTerm{}.ApplyPagination(query, searchParams.Pagination)
	}

	var terms []*models.UserTerm
	if err := query.
		Find(&terms).Error; err != nil {
		return nil, 0, &common.ErrorResponse{
			Code:    404,
			Message: "Failed to fetch joined students",
			Details: err.Error(),
		}
	}

	return terms, totalCount, nil
}

func (r *termRepository) ListJoinedStudentsResults(
	dbRef *gorm.DB,
	studentId uint,
	termId uint,
	filters *(func(*gorm.DB) *gorm.DB),
) ([]*models.CourseItemResult, *common.ErrorResponse) {
	query := dbRef.
		Model(&models.CourseItemResult{}).
		Where("student_id = ?", studentId).
		Where("term_id = ?", termId).
		Preload("CourseItem").
		Preload("TestInstance").
		Preload("ActivityInstance")

	if filters != nil {
		query = (*filters)(query)
	}

	var results []*models.CourseItemResult
	if err := query.
		Find(&results).Error; err != nil {
		return nil, &common.ErrorResponse{
			Code:    404,
			Message: "Failed to fetch joined students",
			Details: err.Error(),
		}
	}

	return results, nil
}

func (r *termRepository) ListJoinedTermsIDs(
	dbRef *gorm.DB,
	studentId uint,
) ([]uint, *common.ErrorResponse) {
	// Get all terms that are already joined by student
	var allJoinedTerms []uint
	if err := dbRef.
		Model(&models.UserTerm{}).
		Where("user_id = ?", studentId).
		Pluck("term_id", &allJoinedTerms).Error; err != nil {
		return nil, &common.ErrorResponse{
			Code:    500,
			Message: "Failed to load all joined terms",
			Details: err.Error(),
		}
	}
	return allJoinedTerms, nil
}

func (r *termRepository) HasInstance(
	dbRef *gorm.DB,
	termId uint,
) (bool, *common.ErrorResponse) {
	// Check generated tests
	var testsCount int64
	if err := dbRef.
		Model(&models.Test{}).
		Where("term_id = ?", termId).
		Count(&testsCount).Error; err != nil {
		return false, &common.ErrorResponse{
			Code:    500,
			Message: "Failed to get number of generated tests",
			Details: err.Error(),
		}
	}

	if testsCount != 0 {
		return true, nil
	}

	// Check activities
	var activityCount int64
	if err := dbRef.
		Model(&models.ActivityInstance{}).
		Where("term_id = ?", termId).
		Count(&activityCount).Error; err != nil {
		return false, &common.ErrorResponse{
			Code:    500,
			Message: "Failed to get number of submitted activities",
			Details: err.Error(),
		}
	}
	return activityCount != 0, nil
}

func (r *termRepository) GetJoinedStudents(
	dbRef *gorm.DB,
	termId uint,
	userId uint,
) (*models.UserTerm, *common.ErrorResponse) {
	var userTerm *models.UserTerm
	if err := dbRef.
		Where("term_id = ?", termId).
		Where("user_id = ?", userId).
		First(&userTerm).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// Not found is NOT an error
			return nil, nil
		}
		// DB failure
		return nil, &common.ErrorResponse{
			Code:    500,
			Message: "Failed to get if user is joined",
		}
	}

	return userTerm, nil
}

func (r *termRepository) GetJoinedActiveTerms(
	dbRef *gorm.DB,
	courseId uint,
	userId uint,
) ([]*models.Term, *common.ErrorResponse) {
	var terms []*models.Term

	now := time.Now()

	if err := dbRef.
		Joins("Joined", dbRef.Where("Joined.user_id = ?", userId)).
		Where("terms.course_id = ?", courseId).
		Where("active_from < ?", now).
		Where("active_to > ?", now).
		Where("Joined.user_id IS NOT NULL OR requires_sign = ?", false).
		Find(&terms).Error; err != nil {
		return nil, &common.ErrorResponse{
			Code:    500,
			Message: "Failed to load active and joined terms",
		}
	}

	return terms, nil
}

func (r *termRepository) GetAvailableTerms(
	dbRef *gorm.DB,
	courseId uint,
	courseItemIds []uint,
	studentId uint,
	studyForm enums.StudyFormEnum,
) ([]*models.Term, *common.ErrorResponse) {
	var terms []*models.Term
	if err := dbRef.
		Model(&models.Term{}).
		InnerJoins("CourseItem", dbRef.Where("study_form = ?", studyForm)).
		Preload("Joined", dbRef.Where("user_terms.user_id = ?", studentId)).
		Preload("CourseItem.Parent").
		Where("terms.course_id = ?", courseId).
		Where("terms.course_item_id in ?", courseItemIds).
		Order("terms.active_from ASC").
		Find(&terms).Error; err != nil {
		return nil, &common.ErrorResponse{
			Code:    500,
			Message: "Failed to fetch terms",
			Details: err.Error(),
		}
	}
	return terms, nil
}
