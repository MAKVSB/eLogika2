package services

import (
	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/repositories"
	"gorm.io/gorm"
)

type CourseServiceI interface {
	GetCourseByID(
		dbRef *gorm.DB,
		courseID uint,
		userID uint,
		userRole enums.CourseUserRoleEnum,
		filters *(func(*gorm.DB) *gorm.DB),
		full bool,
		version *uint,
	) (*models.Course, *common.ErrorResponse)
	GetUserCourses(
		dbRef *gorm.DB,
		userID uint,
		userType *enums.UserTypeEnum,
		includeAnnouncements bool,
	) ([]*models.CourseUser, *common.ErrorResponse)
	GetTutoredClassIDs(
		dbRef *gorm.DB,
		courseID uint,
		userID uint,
		userRole enums.CourseUserRoleEnum,
	) ([]uint, *common.ErrorResponse)
	GetTeachedStudents(
		dbRef *gorm.DB,
		courseID uint,
		userID uint,
		userRole enums.CourseUserRoleEnum,
		filters *(func(*gorm.DB) *gorm.DB),
	) ([]*models.User, *common.ErrorResponse)
	IsStudentTeached(
		dbRef *gorm.DB,
		courseID uint,
		userID uint,
		userRole enums.CourseUserRoleEnum,
		filters *(func(*gorm.DB) *gorm.DB),
		studentId uint,
	) (bool, *models.User, *common.ErrorResponse)
}

type courseService struct {
	courseRepo repositories.CourseRepositoryI
}

func NewCourseService(courseRepo repositories.CourseRepositoryI) CourseServiceI {
	return &courseService{courseRepo}
}

func (r *courseService) GetCourseByID(
	dbRef *gorm.DB,
	courseID uint,
	userID uint,
	userRole enums.CourseUserRoleEnum,
	filters *(func(*gorm.DB) *gorm.DB),
	full bool,
	version *uint,
) (*models.Course, *common.ErrorResponse) {
	switch userRole {
	case enums.CourseUserRoleAdmin, enums.CourseUserRoleGarant, enums.CourseUserRoleTutor:
		return r.courseRepo.GetCourseByID(dbRef, courseID, userID, nil, full, version)
	case enums.CourseUserRoleStudent:

		var courseUser *models.CourseUser
		if err := dbRef.
			Where("course_id = ?", courseID).
			Where("user_id = ?", userID).
			First(&courseUser).Error; err != nil {
			return nil, &common.ErrorResponse{
				Code:    500,
				Message: "Failed to load course data",
			}
		}
		return r.courseRepo.GetCourseByID(dbRef, courseID, userID, nil, full, version)
	default:
		modifier := func(db *gorm.DB) *gorm.DB {
			return db.Where("public = ?", true)
		}
		return r.courseRepo.GetCourseByID(dbRef, courseID, userID, &modifier, full, version)
	}
}

func (s *courseService) GetUserCourses(
	dbRef *gorm.DB,
	userID uint,
	userType *enums.UserTypeEnum,
	includeAnnouncements bool,
) ([]*models.CourseUser, *common.ErrorResponse) {
	return s.courseRepo.GetUserCoursesByUserID(dbRef, userID, userType, includeAnnouncements)
}

func (s *courseService) GetTutoredClassIDs(
	dbRef *gorm.DB,
	courseID uint,
	userID uint,
	userRole enums.CourseUserRoleEnum,
) ([]uint, *common.ErrorResponse) {
	var tutoredClasses []uint

	switch userRole {
	case enums.CourseUserRoleAdmin, enums.CourseUserRoleGarant:
		if err := dbRef.
			Model(&models.ClassTutor{}).
			InnerJoins("Class", dbRef.Where("course_id = ?", courseID)).
			Pluck("class_id", &tutoredClasses).Error; err != nil {
			return nil, &common.ErrorResponse{
				Code:    404,
				Message: "Failed to fetch question",
				Details: err.Error(),
			}
		}
	case enums.CourseUserRoleTutor:
		if err := dbRef.
			Model(&models.ClassTutor{}).
			InnerJoins("Class", dbRef.Where("course_id = ?", courseID)).
			Where("user_id = ?", userID).
			Pluck("class_id", &tutoredClasses).Error; err != nil {
			return nil, &common.ErrorResponse{
				Code:    404,
				Message: "Failed to fetch question",
				Details: err.Error(),
			}
		}

	default:
		return nil, &common.ErrorResponse{
			Code:    401,
			Message: "Not enough permisssion",
		}
	}

	return tutoredClasses, nil
}

func (s *courseService) GetTeachedStudents(
	dbRef *gorm.DB,
	courseID uint,
	userID uint,
	userRole enums.CourseUserRoleEnum,
	filters *(func(*gorm.DB) *gorm.DB),
) ([]*models.User, *common.ErrorResponse) {
	switch userRole {
	case enums.CourseUserRoleAdmin, enums.CourseUserRoleGarant:
		var courseUsers []*models.User
		query := dbRef.Model(&models.User{})
		if filters != nil {
			query = (*filters)(query)
		}

		if err := query.
			InnerJoins("inner join course_users on course_users.user_id = users.id AND course_users.course_id = ? AND roles like ? AND course_users.deleted_at IS NULL", courseID, "%"+enums.CourseUserRoleStudent+"%").
			Order("family_name").
			Find(&courseUsers).Error; err != nil {
			return nil, &common.ErrorResponse{
				Code:    404,
				Message: "Failed to fetch question",
				Details: err.Error(),
			}
		}
		return courseUsers, nil
	case enums.CourseUserRoleTutor:
		tutoredClassIds, err := s.GetTutoredClassIDs(dbRef, courseID, userID, userRole)
		if err != nil {
			return nil, err
		}

		var courseUsers []*models.User
		query := dbRef.Model(&models.User{})
		if filters != nil {
			query = (*filters)(query)
		}

		if err := query.
			InnerJoins("inner join class_students on class_students.user_id = users.id AND class_students.deleted_at IS NULL").
			InnerJoins("inner join classes on classes.id = class_students.class_id AND classes.id in ? AND classes.course_id = ? AND classes.type != ? AND classes.deleted_at IS NULL", tutoredClassIds, courseID, enums.ClassTypeP).
			InnerJoins("inner join course_users on course_users.user_id = users.id AND course_users.course_id = ? AND course_users.deleted_at IS NULL", courseID).
			Distinct().
			Order("family_name").
			Find(&courseUsers).Error; err != nil {
			return nil, &common.ErrorResponse{
				Code:    404,
				Message: "Failed to fetch question",
				Details: err.Error(),
			}
		}
		return courseUsers, nil
	default:
		return nil, &common.ErrorResponse{
			Code:    401,
			Message: "Not enough permisssion",
		}
	}
}

func (s *courseService) IsStudentTeached(
	dbRef *gorm.DB,
	courseID uint,
	userID uint,
	userRole enums.CourseUserRoleEnum,
	filters *(func(*gorm.DB) *gorm.DB),
	studentId uint,
) (bool, *models.User, *common.ErrorResponse) {
	switch userRole {
	case enums.CourseUserRoleAdmin, enums.CourseUserRoleGarant:
		var courseUsers *models.User
		query := dbRef.Model(&models.User{})
		if filters != nil {
			query = (*filters)(query)
		}

		if err := query.
			InnerJoins("inner join course_users on course_users.user_id = users.id AND course_users.course_id = ? AND roles like ? AND course_users.deleted_at IS NULL", courseID, "%"+enums.CourseUserRoleStudent+"%").
			Order("family_name").
			Find(&courseUsers, studentId).Error; err != nil {
			return false, nil, &common.ErrorResponse{
				Code:    404,
				Message: "Failed to fetch question",
				Details: err.Error(),
			}
		}
		return courseUsers != nil && courseUsers.ID != 0, courseUsers, nil
	case enums.CourseUserRoleTutor:
		tutoredClassIds, err := s.GetTutoredClassIDs(dbRef, courseID, userID, userRole)
		if err != nil {
			return false, nil, err
		}

		var courseUsers *models.User
		query := dbRef.Model(&models.User{})
		if filters != nil {
			query = (*filters)(query)
		}

		if err := query.
			InnerJoins("inner join class_students on class_students.user_id = users.id AND class_students.deleted_at IS NULL").
			InnerJoins("inner join classes on classes.id = class_students.class_id AND classes.id in ? AND classes.course_id = ? AND classes.type != ? AND classes.deleted_at IS NULL", tutoredClassIds, courseID, enums.ClassTypeP).
			Order("family_name").
			Find(&courseUsers, studentId).Error; err != nil {
			return false, nil, &common.ErrorResponse{
				Code:    404,
				Message: "Failed to fetch question",
				Details: err.Error(),
			}
		}
		return courseUsers != nil && courseUsers.ID != 0, courseUsers, nil
	default:
		return false, nil, &common.ErrorResponse{
			Code:    401,
			Message: "Not enough permisssion",
		}
	}
}

func FindInResults(results *[]*models.CourseItemResult, courseItemID uint, studentId uint, findSelected bool) []*models.CourseItemResult {
	var result []*models.CourseItemResult
	for _, v := range *results {
		if v.CourseItemID == courseItemID && v.StudentID == studentId {
			if !findSelected {
				result = append(result, v)
			} else if findSelected && v.Selected {
				return []*models.CourseItemResult{v}
			}
		}
	}
	return result
}
