package services

import (
	"errors"
	"time"

	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/repositories"
	services_course_item "elogika.vsb.cz/backend/services/courseItem"
	"gorm.io/gorm"
)

type TermServiceI interface {
	GetTermByID(
		dbRef *gorm.DB,
		courseID uint,
		courseItemID uint,
		termID uint,
		userID uint,
		userRole enums.CourseUserRoleEnum,
		filters *(func(*gorm.DB) *gorm.DB),
		full bool,
		version *uint,
	) (*models.Term, *common.ErrorResponse)
	ListTerms(
		dbRef *gorm.DB,
		courseID uint,
		courseItemID uint,
		userID uint,
		userRole enums.CourseUserRoleEnum,
		filters *(func(*gorm.DB) *gorm.DB),
		full bool,
		searchParams *common.SearchRequest,
	) ([]*models.Term, int64, *common.ErrorResponse)
	GetJoinedActiveTerms(
		dbRef *gorm.DB,
		courseId uint,
		userId uint,
	) ([]*models.Term, *common.ErrorResponse)
	ListJoinedStudents(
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
	) ([]*models.UserTerm, int64, *common.ErrorResponse)
	CheckNoInstance(
		dbRef *gorm.DB,
		termId uint,
	) *common.ErrorResponse
	CheckWithoutStudents(
		dbRef *gorm.DB,
		termId uint,
	) *common.ErrorResponse
	GetJoinedStudents(
		dbRef *gorm.DB,
		termId uint,
		userId uint,
	) (*models.UserTerm, *common.ErrorResponse)
	GetAvailableTerms(
		dbRef *gorm.DB,
		courseId uint,
		courseItemIds []uint,
		studentId uint,
		studyForm enums.StudyFormEnum,
	) ([]*models.Term, *common.ErrorResponse)
	CanJoin(
		dbRef *gorm.DB,
		joinedRecord *models.UserTerm,
		term *models.Term,
		joinUserId uint,
		shouldLock bool,
	) (int, error, *common.ErrorResponse)
	CanLeave(
		dbRef *gorm.DB,
		joinedRecord *models.UserTerm,
		term *models.Term,
		joinUserId uint,
		userRole enums.CourseUserRoleEnum,
	) (error, *common.ErrorResponse)
	JoinStudent(
		dbRef *gorm.DB,
		term *models.Term,
		joinUserId uint,
		bypassChecks bool,
		invokedById uint,
		invokedByRole enums.CourseUserRoleEnum,
	) (*models.UserTerm, *common.ErrorResponse)
}

type termService struct {
	termRepo repositories.TermRepositoryI
}

func NewTermService(termRepo repositories.TermRepositoryI) TermServiceI {
	return &termService{termRepo}
}

func (r *termService) GetTermByID(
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
				Details: "Code: 101",
			}
		}

		// Return term
		return r.termRepo.GetTermByID(dbRef, courseID, courseItemID, termID, userID, nil, full, version)
	default:
		return nil, &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
			Details: "Code: 102",
		}
	}
}

func (r *termService) ListTerms(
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
				Details: "Code: 103",
			}
		}

		terms, count, err := r.termRepo.ListTerms(dbRef, courseID, courseItemID, userID, nil, full, searchParams)
		if err != nil {
			return nil, 0, err
		}

		if courseItem.ParentID != nil {
			parentTerms, parentTermsCount, err := r.ListTerms(dbRef, courseID, *courseItem.ParentID, userID, userRole, filters, full, searchParams)
			if err != nil {
				return nil, 0, err
			}

			for _, term := range parentTerms {
				term.Source = courseItem.Name
			}

			terms = append(terms, parentTerms...)
			count += parentTermsCount
		}

		// Return term
		return terms, count, nil
	default:
		return nil, 0, &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
			Details: "Code: 104",
		}
	}
}

func (r *termService) GetJoinedActiveTerms(
	dbRef *gorm.DB,
	courseId uint,
	userId uint,
) ([]*models.Term, *common.ErrorResponse) {
	return r.termRepo.GetJoinedActiveTerms(dbRef, courseId, userId)
}

func (r *termService) ListJoinedStudents(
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

func (r *termService) CheckNoInstance(
	dbRef *gorm.DB,
	termId uint,
) *common.ErrorResponse {
	hasInstance, err := r.termRepo.HasInstance(dbRef, termId)
	if err != nil {
		return err
	}

	if hasInstance {
		return &common.ErrorResponse{
			Code:    500,
			Message: "Term has test generated or activity submitted",
		}
	}
	return nil
}

func (r *termService) CheckWithoutStudents(
	dbRef *gorm.DB,
	termId uint,
) *common.ErrorResponse {
	_, count, err := r.termRepo.ListJoinedStudents(dbRef, termId, nil, false, nil, false, false)
	if err != nil {
		return err
	}
	if count != 0 {
		return &common.ErrorResponse{
			Code:    500,
			Message: "Term has students joined",
		}
	}
	return nil
}

func (r *termService) GetJoinedStudents(
	dbRef *gorm.DB,
	termId uint,
	userId uint,
) (*models.UserTerm, *common.ErrorResponse) {
	return r.termRepo.GetJoinedStudents(dbRef, termId, userId)
}

func (r *termService) GetAvailableTerms(
	dbRef *gorm.DB,
	courseId uint,
	courseItemIds []uint,
	studentId uint,
	studyForm enums.StudyFormEnum,
) ([]*models.Term, *common.ErrorResponse) {
	return r.termRepo.GetAvailableTerms(dbRef, courseId, courseItemIds, studentId, studyForm)
}

// Special return case (free spaces, can join?, error message, [true if its fatal error, false if error is just informative])
func (r *termService) CanJoin(
	dbRef *gorm.DB,
	joinedRecord *models.UserTerm,
	term *models.Term,
	joinUserId uint,
	shouldLock bool,
) (int, error, *common.ErrorResponse) {
	// Lock every row related to this term if required
	lockString := " WITH (XLOCK, HOLDLOCK)"
	if shouldLock == false {
		lockString = ""
	}

	// Get how many free places are left
	var joinedCount int64
	if err := dbRef.Model(&models.UserTerm{}).
		Table(models.UserTerm{}.TableName()+lockString).
		Where("term_id = ?", term.ID).
		Count(&joinedCount).Error; err != nil {
		return 0, nil, &common.ErrorResponse{
			Code:    0,
			Message: "Failed to join student",
			Details: "Failed to lock table",
		}
	}
	if term.PerClass {
		// Get all students classes
		var studentClassIds []uint
		if err := dbRef.
			Model(&models.ClassStudent{}).
			Where("user_id = ?", joinUserId).
			Pluck("class_id", &studentClassIds).Error; err != nil {
			return 0, nil, &common.ErrorResponse{
				Code:    0,
				Message: "Failed to join student",
				Details: "Failed to fetch student tutors",
			}
		}

		// Get minimum joined per class
		var classJoinedCount struct {
			ClassID uint
			Cnt     int64
		}
		if err := dbRef.
			Table(models.UserTerm{}.TableName()+" WITH (XLOCK, HOLDLOCK)").
			Select("class_id, count(class_students.id) as \"cnt\"").
			Where("user_terms.deleted_at is NULL").
			Where("term_id = ?", term.ID).
			Joins("INNER JOIN class_students ON class_students.user_id = user_terms.user_id AND class_students.class_id in ? AND class_students.deleted_at is NULL ", studentClassIds).
			Group("class_id").
			Order("\"cnt\" ASC").
			Find(&classJoinedCount).Error; err != nil {
			return 0, nil, &common.ErrorResponse{
				Code:    500,
				Message: "Failed to join student",
				Details: "Failed to find term with available slots",
			}
		}
		joinedCount = classJoinedCount.Cnt
	}
	freeSpaces := int(term.StudentsMax) - int(joinedCount)

	//Check requirements

	if freeSpaces <= 0 {
		return freeSpaces, errors.New("term already full"), nil
	}

	if joinedRecord != nil {
		return freeSpaces, errors.New("user already signed in"), nil
	}

	if time.Now().Truncate(time.Minute).Before(term.SignInFrom.Truncate(time.Minute)) {
		return freeSpaces, errors.New("cannot sign in before allowed time"), nil
	}

	if time.Now().Truncate(time.Minute).After(term.SignInTo.Truncate(time.Minute)) {
		return freeSpaces, errors.New("cannot sign in after allowed time"), nil
	}

	//check attempts
	courseItemSrv := services_course_item.NewCourseItemService(repositories.NewCourseItemRepository())
	_, errVal, err := courseItemSrv.GetAttemptsLeft(dbRef, term.CourseID, term.CourseItemID, joinUserId, nil)

	return freeSpaces, errVal, err
}

// Special return case (can leave?, error message, [true if its fatal error, false if error is just informative])
func (r *termService) CanLeave(
	dbRef *gorm.DB,
	joinedRecord *models.UserTerm,
	term *models.Term,
	joinUserId uint,
	userRole enums.CourseUserRoleEnum,
) (error, *common.ErrorResponse) {
	if joinedRecord == nil {
		return errors.New("user not signed in"), nil
	}

	if userRole == enums.CourseUserRoleStudent {
		var existingResults []models.CourseItemResult
		if err := dbRef.
			Where("term_id = ?", term.ID).
			Where("student_id = ?", joinUserId).
			Find(&existingResults).Error; err != nil {
			return nil, &common.ErrorResponse{
				Code:    500,
				Message: "Failed to check if no instances created",
			}
		}

		if len(existingResults) != 0 {
			return errors.New("test or activity has been already started"), nil
		}
	}

	if time.Now().Truncate(time.Minute).Before(term.SignOutFrom.Truncate(time.Minute)) {
		return errors.New("cannot sign out before allowed time"), nil
	}

	if time.Now().Truncate(time.Minute).After(term.SignOutTo.Truncate(time.Minute)) {
		return errors.New("cannot sign out after allowed time"), nil
	}

	return nil, nil
}

func (r *termService) JoinStudent(
	dbRef *gorm.DB,
	term *models.Term,
	joinUserId uint,
	bypassChecks bool,
	invokedById uint,
	invokedByRole enums.CourseUserRoleEnum,
) (*models.UserTerm, *common.ErrorResponse) {
	// Get joined metadata
	joinRecord, err := r.GetJoinedStudents(dbRef, term.ID, joinUserId)
	if err != nil {
		return nil, err
	}

	_, canJoinErr, canJoinErrCritical := r.CanJoin(dbRef, joinRecord, term, joinUserId, true)
	if canJoinErrCritical != nil {
		return nil, canJoinErrCritical
	}
	if canJoinErr != nil {
		if !bypassChecks {
			if errRes, ok := canJoinErr.(common.ErrorResponse); ok {
				return nil, &errRes
			} else {
				return nil, &common.ErrorResponse{
					Code:    500,
					Message: "Failed to sign in to term",
					Details: canJoinErr.Error(),
				}
			}
		} else {
			if canJoinErr.Error() == "user already signed in" {
				return nil, &common.ErrorResponse{
					Code:    500,
					Message: "Failed to sign in to term",
					Details: canJoinErr.Error(),
				}
			}
		}
	}

	// Sign out from terms that are in conflict
	var otherJoinedTerm []*models.UserTerm
	if err := dbRef.
		Where("user_id = ?", joinUserId).
		InnerJoins("Term", dbRef.Where("active_to > ?", time.Now())).
		InnerJoins("Term.CourseItem", dbRef.Where("Term__CourseItem.id = ?", term.CourseItemID)).
		Find(&otherJoinedTerm).Error; err != nil {
		return nil, &common.ErrorResponse{
			Code:    500,
			Message: "Failed to check terms conflicts",
			Details: err.Error(),
		}
	}

	for _, ojt := range otherJoinedTerm {
		canLeaveErr, canLeaveErrCritical := r.CanLeave(dbRef, ojt, ojt.Term, joinUserId, invokedByRole)
		if canLeaveErrCritical != nil {
			return nil, canLeaveErrCritical
		}

		if canLeaveErr != nil && !bypassChecks {
			if errRes, ok := canLeaveErr.(common.ErrorResponse); ok {
				return nil, &errRes
			} else {
				return nil, &common.ErrorResponse{
					Code:    500,
					Message: "Failed to sign out of term",
					Details: canLeaveErr.Error(),
				}
			}
		}

		ojt.DeletedByID = &invokedById
		if err := dbRef.Save(&ojt).Error; err != nil {
			return nil, &common.ErrorResponse{
				Code:    500,
				Message: "Failed to sign out from joined term",
			}
		}
		if err := dbRef.Delete(&ojt).Error; err != nil {
			return nil, &common.ErrorResponse{
				Code:    500,
				Message: "Failed to sign out from joined term",
			}
		}
	}

	// Finally join student and return
	termJoin := &models.UserTerm{
		ID:          0,
		CreatedByID: invokedById,
		UserID:      joinUserId,
		TermID:      term.ID,
	}

	if err := dbRef.Save(&termJoin).Error; err != nil {
		return nil, &common.ErrorResponse{
			Code:    500,
			Message: "Failed to join term",
			Details: err.Error(),
		}
	}

	return termJoin, nil
}
