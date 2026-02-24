package services

import (
	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/repositories"
	"gorm.io/gorm"
)

type ActivityService struct {
	activityRepo *repositories.ActivityRepository
}

func NewActivityService(repo *repositories.ActivityRepository) *ActivityService {
	return &ActivityService{activityRepo: repo}
}

func (r *ActivityService) GetActivityInstanceByID(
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
			}
		}
		return activityInstance, nil
	default:
		return nil, &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
		}
	}
}

func (r *ActivityService) ListActivityInstances(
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
		}
	}
}
