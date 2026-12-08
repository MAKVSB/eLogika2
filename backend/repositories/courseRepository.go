package repositories

import (
	"strconv"
	"time"

	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"gorm.io/gorm"
)

type CourseRepositoryI interface {
	GetCourseByID(
		dbRef *gorm.DB,
		courseID uint,
		userID uint,
		filters *(func(*gorm.DB) *gorm.DB),
		full bool,
		version *uint,
	) (*models.Course, *common.ErrorResponse)
	GetStudentTutorIds(
		dbRef *gorm.DB,
		courseId uint,
		studentID uint,
	) ([]uint, *common.ErrorResponse)
	GetUserCoursesByUserID(
		dbRef *gorm.DB,
		userID uint,
		userType *enums.UserTypeEnum,
		includeAnnouncements bool,
	) ([]*models.CourseUser, *common.ErrorResponse)
	GetCourseGarantsIds(
		dbRef *gorm.DB,
		courseId uint,
	) ([]uint, *common.ErrorResponse)
	GetCourseUser(
		dbRef *gorm.DB,
		courseId uint,
		userId uint,
	) (*models.CourseUser, *common.ErrorResponse)
}

type courseRepository struct{}

func NewCourseRepository() CourseRepositoryI {
	return &courseRepository{}
}

func (r *courseRepository) GetCourseByID(
	dbRef *gorm.DB,
	courseID uint,
	userID uint,
	filters *(func(*gorm.DB) *gorm.DB),
	full bool,
	version *uint,
) (*models.Course, *common.ErrorResponse) {
	query := dbRef

	if filters != nil {
		query = (*filters)(query)
	}

	if full {
		query = query.Preload("ContentFiles")
	}

	var course *models.Course
	if err := query.
		First(&course, courseID).Error; err != nil {
		return nil, &common.ErrorResponse{
			Code:    404,
			Message: "Failed to fetch question",
			Details: err.Error(),
		}
	}

	if version != nil {
		if course.Version != *version {
			return nil, &common.ErrorResponse{
				Code:    409,
				Message: "Version mismatched",
				Details: strconv.Itoa(int(*version)) + " " + strconv.Itoa(int(course.Version)),
			}
		}
	}

	return course, nil
}

func (r *courseRepository) GetStudentTutorIds(
	dbRef *gorm.DB,
	courseId uint,
	studentID uint,
) ([]uint, *common.ErrorResponse) {
	var tutors []uint
	if err := dbRef.
		Model(&models.ClassTutor{}).
		Select("class_tutors.user_id").
		InnerJoins("Class", dbRef.Select("class.id").Where("Class.type != ?", enums.ClassTypeP).Where("Class.course_id = ?", courseId)).
		InnerJoins("Class.Students", dbRef.Select("class.id").Where("Class__Students.user_id = ?", studentID)).
		Pluck("class_tutors.user_id", &tutors).Error; err != nil {
		return nil, &common.ErrorResponse{
			Code:    401,
			Message: "Failed to load student tutors",
		}
	}

	return tutors, nil
}

func (r *courseRepository) GetUserCoursesByUserID(
	dbRef *gorm.DB,
	userID uint,
	userType *enums.UserTypeEnum,
	includeAnnouncements bool,
) ([]*models.CourseUser, *common.ErrorResponse) {
	if userType != nil && *userType == enums.UserTypeAdmin {
		var courses []models.Course
		query := dbRef

		if includeAnnouncements {
			query = query.Preload("Announcements", func(db *gorm.DB) *gorm.DB {
				return db.
					Where("active = ?", true).
					Where("time_from IS NULL OR time_from <= ?", time.Now()).
					Where("time_to IS NULL OR time_to >= ?", time.Now()).
					Where("created_by_role = ? OR created_by_role = ? ", enums.CourseUserRoleAdmin, enums.CourseUserRoleGarant).
					Joins("UpdatedBy")
			})
		}

		if err := query.Find(&courses).Error; err != nil {
			return nil, &common.ErrorResponse{
				Code:    401,
				Message: "Failed to load courses",
			}
		}

		userCourses := make([]*models.CourseUser, len(courses))
		for i, c := range courses {
			userCourses[i] = &models.CourseUser{
				CourseID: c.ID,
				UserID:   userID,
				Roles:    enums.CourseUserRoleEnumAll,
				Course:   &c,
			}
		}

		return userCourses, nil
	} else {
		var userCourses []*models.CourseUser
		if err := dbRef.
			Preload("Course").
			Where("user_id = ?", userID).Find(&userCourses).Error; err != nil {
			return nil, &common.ErrorResponse{
				Code:    401,
				Message: "Failed to load courses",
			}
		}

		if includeAnnouncements {
			for _, userCourse := range userCourses {
				tutorIds, err := r.GetStudentTutorIds(dbRef, userCourse.CourseID, userID)
				if err != nil {
					return nil, err
				}
				if err := dbRef.Joins("UpdatedBy").
					Where("announcements.course_id = ?", userCourse.CourseID).
					Where("active = ?", true).
					Where("time_from IS NULL OR time_from <= ?", time.Now()).
					Where("time_to IS NULL OR time_to >= ?", time.Now()).
					Where(
						"(created_by_role = ? and created_by_id in ?) or created_by_role = ? or created_by_role = ?",
						enums.CourseUserRoleTutor,
						tutorIds,
						enums.CourseUserRoleGarant,
						enums.CourseUserRoleAdmin,
					).
					Find(&userCourse.Course.Announcements).Error; err != nil {
					return nil, &common.ErrorResponse{
						Code:    401,
						Message: "Failed to load courses",
					}
				}
			}
		}

		return userCourses, nil
	}
}

func (r *courseRepository) GetCourseGarantsIds(
	dbRef *gorm.DB,
	courseId uint,
) ([]uint, *common.ErrorResponse) {

	var garantIDs []uint

	if err := dbRef.
		Model(&models.CourseUser{}).
		Preload("Course").
		Where("roles like ?", "%"+enums.CourseUserRoleGarant+"%").
		Pluck("user_id", &garantIDs).Error; err != nil {
		return nil, &common.ErrorResponse{
			Code:    401,
			Message: "Failed to load garants",
			Details: err.Error(),
		}
	}
	return garantIDs, nil
}

func (r *courseRepository) GetCourseUser(
	dbRef *gorm.DB,
	courseId uint,
	userId uint,
) (*models.CourseUser, *common.ErrorResponse) {
	var courseUser *models.CourseUser
	if err := dbRef.
		Where("user_id = ?", userId).
		Where("course_id = ?", courseId).
		First(&courseUser).Error; err != nil {
		return nil, &common.ErrorResponse{
			Code:    404,
			Message: "User not in course",
		}
	}

	return courseUser, nil
}
