package services

import (
	"time"

	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/repositories"
	"gorm.io/gorm"
)

type ActivityServiceI interface {
	GetActivityInstanceByID(
		dbRef *gorm.DB,
		courseID uint,
		activityID uint,
		userID uint,
		userRole enums.CourseUserRoleEnum,
		filters *(func(*gorm.DB) *gorm.DB),
		full bool,
	) (*models.ActivityInstance, *common.ErrorResponse)
	ListActivityInstances(
		dbRef *gorm.DB,
		courseItemID uint,
		termID *uint,
		userID uint,
		userRole enums.CourseUserRoleEnum,
		filters *(func(*gorm.DB) *gorm.DB),
		full bool,
		searchParams *common.SearchRequest,
	) ([]*models.ActivityInstance, int64, *common.ErrorResponse)
	CheckAnotherInstanceNotRunning(
		dbRef *gorm.DB,
		courseItemId uint,
		studentId uint,
	) (bool, *common.ErrorResponse)
	GetStudentOnlineInstances(
		dbRef *gorm.DB,
		studentId uint,
	) ([]*models.ActivityInstance, *common.ErrorResponse)
}

type activityService struct {
	activityRepo repositories.ActivityRepositoryI
}

func NewActivityService(activityRepo repositories.ActivityRepositoryI) ActivityServiceI {
	return &activityService{activityRepo}
}

func (r *activityService) GetActivityInstanceByID(
	dbRef *gorm.DB,
	courseID uint,
	activityID uint,
	userID uint,
	userRole enums.CourseUserRoleEnum,
	filters *(func(*gorm.DB) *gorm.DB),
	full bool,
) (*models.ActivityInstance, *common.ErrorResponse) {
	switch userRole {
	case enums.CourseUserRoleAdmin:
		return r.activityRepo.GetActivityInstanceByID(dbRef, activityID, userID, filters, full)
	case enums.CourseUserRoleGarant:
		return r.activityRepo.GetActivityInstanceByID(dbRef, activityID, userID, filters, full)
	case enums.CourseUserRoleTutor:
		activityInstance, err := r.activityRepo.GetActivityInstanceByID(dbRef, activityID, userID, filters, full)
		if err != nil {
			return nil, err
		}

		courseService := NewCourseService(repositories.NewCourseRepository())
		isTeached, _, err := courseService.IsStudentTeached(dbRef, courseID, userID, userRole, nil, activityInstance.ParticipantID)
		if err != nil {
			return nil, err
		}
		if !isTeached {
			return nil, &common.ErrorResponse{
				Code:    403,
				Message: "Not enough permissions",
				Details: "Code: 84",
			}
		}
		return activityInstance, nil
	case enums.CourseUserRoleStudent:
		modifier := func(db *gorm.DB) *gorm.DB {
			if filters != nil {
				db = (*filters)(db)
			}
			return db.Where("participant_id = ?", userID)
		}
		return r.activityRepo.GetActivityInstanceByID(dbRef, activityID, userID, &modifier, full)
	default:
		return nil, &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
			Details: "Code: 85",
		}
	}
}

func (r *activityService) ListActivityInstances(
	dbRef *gorm.DB,
	courseItemID uint,
	termID *uint,
	userID uint,
	userRole enums.CourseUserRoleEnum,
	filters *(func(*gorm.DB) *gorm.DB),
	full bool,
	searchParams *common.SearchRequest,
) ([]*models.ActivityInstance, int64, *common.ErrorResponse) {
	switch userRole {
	case enums.CourseUserRoleAdmin:
		return r.activityRepo.ListActivityInstances(dbRef, courseItemID, termID, userID, filters, full, searchParams)
	case enums.CourseUserRoleGarant:
		return r.activityRepo.ListActivityInstances(dbRef, courseItemID, termID, userID, filters, full, searchParams)
	case enums.CourseUserRoleTutor:
		// TODO TODO TODO
		var tutoredClasses []uint
		if err := dbRef.
			Model(&models.ClassTutor{}).
			Where("user_id = ?", userID).
			Pluck("class_id", &tutoredClasses).Error; err != nil {
			return nil, 0, &common.ErrorResponse{
				Code:    404,
				Message: "Failed to fetch tutored classes",
				Details: err.Error(),
			}
		}
		modifier := func(db *gorm.DB) *gorm.DB {
			if filters != nil {
				db = (*filters)(db)
			}
			return db.Joins("INNER JOIN class_students ON class_students.user_id = activity_instances.participant_id AND class_students.class_id in ?", tutoredClasses)
		}
		return r.activityRepo.ListActivityInstances(dbRef, courseItemID, termID, userID, &modifier, full, searchParams)
	default:
		return nil, 0, &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
			Details: "Code: 91",
		}
	}
}

func (ts *activityService) CheckAnotherInstanceNotRunning(
	dbRef *gorm.DB,
	courseItemId uint,
	studentId uint,
) (bool, *common.ErrorResponse) {
	var instances int64

	if err := dbRef.
		Model(&models.ActivityInstance{}).
		Where("activity_instances.course_item_id = ?", courseItemId).
		InnerJoins("Term", dbRef.Where("Term.active_from < ? AND Term.active_to > ?", time.Now(), time.Now())).
		Where("participant_id = ?", studentId).
		Count(&instances).Error; err != nil {
		return false, &common.ErrorResponse{
			Code:    500,
			Message: "Failed to load active or ready instances 1",
			Details: err.Error(),
		}
	}

	return instances == 0, nil
}

func (ts *activityService) GetStudentOnlineInstances(
	dbRef *gorm.DB,
	studentId uint,
) ([]*models.ActivityInstance, *common.ErrorResponse) {
	var instances []*models.ActivityInstance

	if err := dbRef.
		InnerJoins("Term").
		InnerJoins("CourseItem").
		Where("Term.active_from < ? AND Term.active_to > ?", time.Now(), time.Now()).
		Where("participant_id = ?", studentId).
		Find(&instances).Error; err != nil {
		return nil, &common.ErrorResponse{
			Code:    500,
			Message: "Failed to load active or ready instances 2",
		}
	}

	return instances, nil
}
