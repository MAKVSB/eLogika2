package services

import (
	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/repositories"
	services_course_item "elogika.vsb.cz/backend/services/courseItem"
	"gorm.io/gorm"
)

type TermService struct {
	termRepo *repositories.TermRepository
}

func NewTermService(repo *repositories.TermRepository) *TermService {
	return &TermService{termRepo: repo}
}

func (r *TermService) GetTermByID(
	dbRef *gorm.DB,
	courseID uint,
	courseItemID uint,
	termID uint,
	userID uint,
	userRole enums.CourseUserRoleEnum,
	filters *(func(*gorm.DB) *gorm.DB),
	full bool,
	version *uint,
) (*models.Term, *common.ErrorResponse) {
	switch userRole {
	case enums.CourseUserRoleAdmin, enums.CourseUserRoleGarant, enums.CourseUserRoleTutor:
		// Can user see the course item
		courseItemService := services_course_item.NewCourseItemService(repositories.NewCourseItemRepository())
		courseItem, err := courseItemService.GetCourseItemByID(dbRef, courseID, courseItemID, userID, userRole, nil, false, nil)
		if err != nil {
			return nil, err
		}
		if !courseItem.IsManagable {
			return nil, &common.ErrorResponse{
				Code:    403,
				Message: "Not enough permissions",
			}
		}

		// Return term
		return r.termRepo.GetTermByID(initializers.DB, courseID, courseItemID, termID, userID, nil, full, version)
	default:
		return nil, &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
		}
	}
}

func (r *TermService) ListTerms(
	dbRef *gorm.DB,
	courseID uint,
	courseItemID uint,
	userID uint,
	userRole enums.CourseUserRoleEnum,
	filters *(func(*gorm.DB) *gorm.DB),
	full bool,
	searchParams *common.SearchRequest,
) ([]*models.Term, int64, *common.ErrorResponse) {
	switch userRole {
	case enums.CourseUserRoleAdmin, enums.CourseUserRoleGarant, enums.CourseUserRoleTutor:
		// Can user see the course item
		cis := services_course_item.NewCourseItemService(repositories.NewCourseItemRepository())
		courseItem, err := cis.GetCourseItemByID(dbRef, courseID, courseItemID, userID, userRole, filters, false, nil)
		if err != nil {
			return nil, 0, err
		}
		if !courseItem.IsManagable {
			return nil, 0, &common.ErrorResponse{
				Code:    403,
				Message: "Not enough permissions",
			}
		}

		// Return term
		return r.termRepo.ListTerms(dbRef, courseID, courseItemID, userID, nil, full, searchParams)
	default:
		// TODO student will probably also have access to this endpoint
		return nil, 0, &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
		}
	}
}

func (r *TermService) ListJoinedStudents(
	dbRef *gorm.DB,
	termID uint,
	userID uint,
	userRole enums.CourseUserRoleEnum,
	filters *(func(*gorm.DB) *gorm.DB),
	full bool,
	searchParams *common.SearchRequest,
	skipUsersWithInstance bool,
	showHistory bool,
	loadInstances bool,
) ([]*models.UserTerm, int64, *common.ErrorResponse) {
	joinedStudents, count, err := r.termRepo.ListJoinedStudents(dbRef, termID, filters, false, searchParams, skipUsersWithInstance, showHistory)
	if err != nil {
		return nil, 0, err
	}

	// Preload results and instance for each student
	if loadInstances {
		for _, joinedStudent := range joinedStudents {
			joinedStudent.Results, err = r.termRepo.ListJoinedStudentsResults(dbRef, joinedStudent.UserID, termID, nil)
			if err != nil {
				return nil, 0, err
			}
		}
	}

	return joinedStudents, count, err
}

// func (r *TermService) GetActiveTerms(
// 	dbRef *gorm.DB,
// 	courseID uint,
// ) {

// }
