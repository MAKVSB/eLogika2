package services

import (
	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/repositories"
	"gorm.io/gorm"
)

type ClassServiceI interface {
	GetClassByID(
		dbRef *gorm.DB,
		courseID uint,
		classID uint,
		userID uint,
		userRole enums.CourseUserRoleEnum,
		filters *(func(*gorm.DB) *gorm.DB),
		full bool,
		version *uint,
	) (*models.Class, *common.ErrorResponse)
	ListClasses(
		dbRef *gorm.DB,
		courseID uint,
		userID uint,
		userRole enums.CourseUserRoleEnum,
		filters *(func(*gorm.DB) *gorm.DB),
		full bool,
		searchParams *common.SearchRequest,
	) ([]*models.Class, int64, *common.ErrorResponse)
	AddTutor(
		dbRef *gorm.DB,
		courseId uint,
		classId uint,
		userId uint,
	) *common.ErrorResponse
	AddStudent(
		dbRef *gorm.DB,
		courseId uint,
		classId uint,
		studentId uint,
	) *common.ErrorResponse
}

type classService struct {
	classRepo  repositories.ClassRepositoryI
	courseRepo repositories.CourseRepositoryI
}

func NewClassService(classRepo repositories.ClassRepositoryI, courseRepo repositories.CourseRepositoryI) ClassServiceI {
	return &classService{classRepo, courseRepo}
}

func (r *classService) GetClassByID(
	dbRef *gorm.DB,
	courseID uint,
	classID uint,
	userID uint,
	userRole enums.CourseUserRoleEnum,
	filters *(func(*gorm.DB) *gorm.DB),
	full bool,
	version *uint,
) (*models.Class, *common.ErrorResponse) {
	switch userRole {
	case enums.CourseUserRoleAdmin:
		return r.classRepo.GetClassByID(dbRef, courseID, classID, userID, filters, full, version)
	case enums.CourseUserRoleGarant:
		return r.classRepo.GetClassByID(dbRef, courseID, classID, userID, filters, full, version)
	case enums.CourseUserRoleTutor:
		modifier := func(db *gorm.DB) *gorm.DB {
			if filters != nil {
				db = (*filters)(db)
			}
			return db.Joins("inner join class_tutors as help1 on help1.class_id = classes.id AND help1.user_id = ? AND help1.deleted_at is NULL", userID)
		}
		return r.classRepo.GetClassByID(dbRef, courseID, classID, userID, &modifier, full, version)
	default:
		return nil, &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
			Details: "Code: 94",
		}
	}
}

func (r *classService) ListClasses(
	dbRef *gorm.DB,
	courseID uint,
	userID uint,
	userRole enums.CourseUserRoleEnum,
	filters *(func(*gorm.DB) *gorm.DB),
	full bool,
	searchParams *common.SearchRequest,
) ([]*models.Class, int64, *common.ErrorResponse) {
	switch userRole {
	case enums.CourseUserRoleAdmin:
		return r.classRepo.ListClasses(dbRef, courseID, userID, filters, true, searchParams)
	case enums.CourseUserRoleGarant:
		return r.classRepo.ListClasses(dbRef, courseID, userID, filters, true, searchParams)
	case enums.CourseUserRoleTutor:
		modifier := func(db *gorm.DB) *gorm.DB {
			if filters != nil {
				db = (*filters)(db)
			}
			return db.Joins("inner join class_tutors as help1 on help1.class_id = classes.id AND help1.user_id = ? AND help1.deleted_at is NULL", userID)
		}
		return r.classRepo.ListClasses(dbRef, courseID, userID, &modifier, true, searchParams)
	default:
		return nil, 0, &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
			Details: "Code: 100",
		}
	}

}

func (r *classService) AddTutor(
	dbRef *gorm.DB,
	courseId uint,
	classId uint,
	userId uint,
) *common.ErrorResponse {
	courseUser, err := r.courseRepo.GetCourseUser(dbRef, courseId, userId)
	if err != nil {
		return err
	}

	if !courseUser.HasRole(enums.CourseUserRoleTutor) && !courseUser.HasRole(enums.CourseUserRoleGarant) {
		return &common.ErrorResponse{
			Code:    409,
			Message: "User does not have tutor or garant role",
		}
	}

	tutor, err := r.classRepo.GetTutor(dbRef, classId, userId)
	if err != nil {
		return err
	}

	if tutor != nil && tutor.ID != 0 {
		return nil
	}

	if err := dbRef.Save(&models.ClassTutor{
		UserID:  userId,
		ClassID: classId,
	}).Error; err != nil {
		return &common.ErrorResponse{
			Code:    500,
			Message: "Failed to insert class tutor",
		}
	}
	return nil
}

func (r *classService) AddStudent(
	dbRef *gorm.DB,
	courseId uint,
	classId uint,
	userId uint,
) *common.ErrorResponse {
	courseUser, err := r.courseRepo.GetCourseUser(dbRef, courseId, userId)
	if err != nil {
		return err
	}

	if !courseUser.HasRole(enums.CourseUserRoleStudent) {
		return &common.ErrorResponse{
			Code:    409,
			Message: "User does not have student role",
		}
	}

	student, err := r.classRepo.GetStudent(dbRef, classId, userId)
	if err != nil {
		return err
	}

	if student != nil && student.ID != 0 {
		return nil
	}

	if err := dbRef.Save(&models.ClassStudent{
		UserID:  userId,
		ClassID: classId,
	}).Error; err != nil {
		return &common.ErrorResponse{
			Code:    500,
			Message: "Failed to insert class student",
		}
	}
	return nil
}
