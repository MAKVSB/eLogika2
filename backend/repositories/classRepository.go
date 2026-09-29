package repositories

import (
	"strconv"

	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common"
	"gorm.io/gorm"
)

type ClassRepositoryI interface {
	GetClassByID(
		dbRef *gorm.DB,
		courseId uint,
		classID uint,
		userId uint,
		filters *(func(*gorm.DB) *gorm.DB),
		full bool,
		version *uint,
	) (*models.Class, *common.ErrorResponse)
	ListClasses(
		dbRef *gorm.DB,
		courseId uint,
		userId uint,
		filters *(func(*gorm.DB) *gorm.DB),
		full bool,
		searchParams *common.SearchRequest,
	) ([]*models.Class, int64, *common.ErrorResponse)
	ListClassStudents(
		dbRef *gorm.DB,
		courseId uint,
		classID uint,
		userId uint,
		filters *(func(*gorm.DB) *gorm.DB),
		full bool,
		searchParams *common.SearchRequest,
	) ([]*models.User, int64, *common.ErrorResponse)
	ListClassTutors(
		dbRef *gorm.DB,
		courseId uint,
		classID uint,
		userId uint,
		filters *(func(*gorm.DB) *gorm.DB),
		full bool,
		searchParams *common.SearchRequest,
	) ([]*models.User, int64, *common.ErrorResponse)
	GetTutor(
		dbRef *gorm.DB,
		classId uint,
		userId uint,
	) (*models.ClassTutor, *common.ErrorResponse)
	GetStudent(
		dbRef *gorm.DB,
		classId uint,
		userId uint,
	) (*models.ClassStudent, *common.ErrorResponse)
}

type classRepository struct{}

func NewClassRepository() ClassRepositoryI {
	return &classRepository{}
}

func (r *classRepository) GetClassByID(
	dbRef *gorm.DB,
	courseId uint,
	classID uint,
	userId uint,
	filters *(func(*gorm.DB) *gorm.DB),
	full bool,
	version *uint,
) (*models.Class, *common.ErrorResponse) {
	query := dbRef.
		Where("id = ?", classID).
		Where("course_id = ?", courseId).
		Preload("Tutors", func(db *gorm.DB) *gorm.DB {
			return db.
				InnerJoins("User")
		})

	if filters != nil {
		query = (*filters)(query)
	}

	if full {
		query = query.
			Preload("Students", func(db *gorm.DB) *gorm.DB {
				return db.
					InnerJoins("User")
			}).
			Preload("Tutors", func(db *gorm.DB) *gorm.DB {
				return db.
					InnerJoins("User")
			})
	}

	var class *models.Class
	if err := query.
		First(&class, classID).Error; err != nil {
		return nil, &common.ErrorResponse{
			Code:    404,
			Message: "Failed to fetch class",
			Details: err.Error(),
		}
	}

	if version != nil {
		if class.Version != *version {
			return nil, &common.ErrorResponse{
				Code:    409,
				Message: "Version mismatched",
				Details: strconv.Itoa(int(*version)) + " " + strconv.Itoa(int(class.Version)),
			}
		}
	}

	return class, nil
}

func (r *classRepository) ListClasses(
	dbRef *gorm.DB,
	courseId uint,
	userId uint,
	filters *(func(*gorm.DB) *gorm.DB),
	full bool,
	searchParams *common.SearchRequest,
) ([]*models.Class, int64, *common.ErrorResponse) {
	var err *common.ErrorResponse
	query := dbRef.
		Model(&models.Class{}).
		Where("course_id = ?", courseId).
		Preload("Tutors", func(db *gorm.DB) *gorm.DB {
			return db.
				InnerJoins("User")
		})

	if filters != nil {
		query = (*filters)(query)
	}

	if full {
		query = query.
			Preload("Students", func(db *gorm.DB) *gorm.DB {
				return db.
					InnerJoins("User")
			}).
			Preload("Tutors", func(db *gorm.DB) *gorm.DB {
				return db.
					InnerJoins("User")
			})
	}

	// Apply filters, sorting, pagination
	if searchParams != nil {
		query, err = models.Class{}.ApplyFilters(query, searchParams.ColumnFilters, models.Class{}, map[string]interface{}{}, "")
		if err != nil {
			return nil, 0, err
		}
		query = models.Class{}.ApplySorting(query, searchParams.Sorting, "id DESC")
	}
	totalCount := models.Class{}.GetCount(query) // Gets count before pagination
	if searchParams != nil {
		query = models.Class{}.ApplyPagination(query, searchParams.Pagination)
	}

	var classs []*models.Class
	if err := query.
		Find(&classs).Error; err != nil {
		return nil, 0, &common.ErrorResponse{
			Code:    404,
			Message: "Failed to fetch class",
			Details: err.Error(),
		}
	}

	return classs, totalCount, nil
}

func (r *classRepository) ListClassStudents(
	dbRef *gorm.DB,
	courseId uint,
	classID uint,
	userId uint,
	filters *(func(*gorm.DB) *gorm.DB),
	full bool,
	searchParams *common.SearchRequest,
) ([]*models.User, int64, *common.ErrorResponse) {
	var err *common.ErrorResponse
	query := dbRef.
		Model(&models.User{}).
		InnerJoins("INNER JOIN class_students ON class_students.user_id = users.id AND class_id = ? AND class_students.deleted_at IS NULL", classID)

	if filters != nil {
		query = (*filters)(query)
	}

	if full {
	}

	// Apply filters, sorting, pagination
	if searchParams != nil {
		query, err = models.User{}.ApplyFilters(query, searchParams.ColumnFilters, models.User{}, map[string]interface{}{}, "")
		if err != nil {
			return nil, 0, err
		}
		query = models.User{}.ApplySorting(query, searchParams.Sorting, "")
	}
	totalCount := models.User{}.GetCount(query) // Gets count before pagination
	if searchParams != nil {
		query = models.User{}.ApplyPagination(query, searchParams.Pagination)
	}

	var classStudents []*models.User
	if err := query.
		Find(&classStudents).Error; err != nil {
		return nil, 0, &common.ErrorResponse{
			Code:    404,
			Message: "Failed to fetch class students",
			Details: err.Error(),
		}
	}

	return classStudents, totalCount, nil
}

func (r *classRepository) ListClassTutors(
	dbRef *gorm.DB,
	courseId uint,
	classID uint,
	userId uint,
	filters *(func(*gorm.DB) *gorm.DB),
	full bool,
	searchParams *common.SearchRequest,
) ([]*models.User, int64, *common.ErrorResponse) {
	var err *common.ErrorResponse
	query := dbRef.
		Model(&models.User{}).
		InnerJoins("INNER JOIN class_tutors ON class_tutors.user_id = users.id AND class_id = ? AND class_tutors.deleted_at IS NULL", classID)

	if filters != nil {
		query = (*filters)(query)
	}

	if full {
	}

	// Apply filters, sorting, pagination
	if searchParams != nil {
		query, err = models.User{}.ApplyFilters(query, searchParams.ColumnFilters, models.User{}, map[string]interface{}{}, "")
		if err != nil {
			return nil, 0, err
		}
		query = models.User{}.ApplySorting(query, searchParams.Sorting, "")
	}
	totalCount := models.User{}.GetCount(query) // Gets count before pagination
	if searchParams != nil {
		query = models.User{}.ApplyPagination(query, searchParams.Pagination)
	}

	var classTutors []*models.User
	if err := query.
		Find(&classTutors).Error; err != nil {
		return nil, 0, &common.ErrorResponse{
			Code:    404,
			Message: "Failed to fetch class students",
			Details: err.Error(),
		}
	}

	return classTutors, totalCount, nil
}

func (r *classRepository) GetTutor(
	dbRef *gorm.DB,
	classId uint,
	userId uint,
) (*models.ClassTutor, *common.ErrorResponse) {
	var classTutor *models.ClassTutor
	if err := dbRef.
		Where("user_id = ?", userId).
		Where("class_id = ?", classId).
		Find(&classTutor).Error; err != nil {
		return nil, &common.ErrorResponse{
			Code:    500,
			Message: "Failed to validate if user already is tutor",
		}
	}

	if classTutor.ID == 0 {
		return nil, nil
	}

	return classTutor, nil
}

func (r *classRepository) GetStudent(
	dbRef *gorm.DB,
	classId uint,
	userId uint,
) (*models.ClassStudent, *common.ErrorResponse) {
	var classStudent *models.ClassStudent
	if err := dbRef.
		Where("user_id = ?", userId).
		Where("class_id = ?", classId).
		Find(&classStudent).Error; err != nil {
		return nil, &common.ErrorResponse{
			Code:    500,
			Message: "Failed to validate if user already is student",
		}
	}

	if classStudent.ID == 0 {
		return nil, nil
	}

	return classStudent, nil
}
