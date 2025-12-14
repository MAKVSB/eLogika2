package services

import (
	"fmt"

	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/modules/course_items/dtos"
	"elogika.vsb.cz/backend/repositories"
	services_course_item "elogika.vsb.cz/backend/services/courseItem"
	"elogika.vsb.cz/backend/utils"
	"gorm.io/gorm"
)

type CourseService struct {
	courseRepo *repositories.CourseRepository
}

func NewCourseService(repo *repositories.CourseRepository) *CourseService {
	return &CourseService{courseRepo: repo}
}

func (r *CourseService) GetCourseByID(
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
		if err := initializers.DB.
			Where("course_id = ?", courseID).
			Where("user_id = ?", userID).
			First(&courseUser).Error; err != nil {
			return nil, &common.ErrorResponse{
				Code:    500,
				Message: "Failed to commit changes",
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

func (s *CourseService) GetUserCourses(
	dbRef *gorm.DB,
	userID uint,
	userType *enums.UserTypeEnum,
	includeAnnouncements bool,
) ([]*models.CourseUser, *common.ErrorResponse) {
	return s.courseRepo.GetUserCoursesByUserID(dbRef, userID, userType, includeAnnouncements)
}

func (s *CourseService) GetTutoredClassIDs(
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
			InnerJoins("Class", initializers.DB.Where("course_id = ?", courseID).Where("type != ?", enums.ClassTypeP)).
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
			InnerJoins("Class", initializers.DB.Where("course_id = ?", courseID).Where("type != ?", enums.ClassTypeP)).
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

func (s *CourseService) GetTeachedStudents(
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

func (s *CourseService) IsStudentTeached(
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

// Returns dto, points to count to parent, passed, optional
func (s *CourseService) CalculateItemResult(ci *models.CourseItem, studentId uint, allResults *[]*models.CourseItemResult, returnResults bool, forceInclude bool) (dtos.StudentCourseItemDTO, float64, bool, bool, []*dtos.CourseItemResultDTO) {
	dto := dtos.StudentCourseItemDTO{}.From(ci)
	passed := true
	points := float64(0)
	passedOptionalCount := 0
	resultDtos := make([]*dtos.CourseItemResultDTO, 0)

	switch ci.Type {
	case enums.CourseItemTypeActivity, enums.CourseItemTypeTest:
		var selectedResult *models.CourseItemResult
		if returnResults {
			itemResults := services_course_item.FindInResults(allResults, ci.ID, studentId, nil, false)

			dto.Results = make([]*dtos.CourseItemResultDTO, len(itemResults))
			for _, itemResult := range itemResults {
				irDto := dtos.CourseItemResultDTO{}.From(itemResult)
				resultDtos = append(resultDtos, &irDto)
			}

			selectedResults := services_course_item.FindInResults(&itemResults, ci.ID, studentId, nil, true)
			if len(selectedResults) != 0 {
				selectedResult = selectedResults[0]
			}
		} else {
			selectedResults := services_course_item.FindInResults(allResults, ci.ID, studentId, nil, true)
			if len(selectedResults) != 0 {
				selectedResult = selectedResults[0]
			}
		}

		if selectedResult == nil {
			if ci.Mandatory {
				passed = false
			}
		} else {
			points = selectedResult.PointsTotal
			if ci.Mandatory {
				if points < float64(ci.PointsMin) {
					passed = false
				}
			}
		}
	case enums.CourseItemTypeGroup:
		for _, ciChildren := range ci.Children {
			innerDto, innerPoints, innerPassed, innerMandatory, innerResults := s.CalculateItemResult(ciChildren, studentId, allResults, returnResults, forceInclude)

			if returnResults && innerResults != nil {
				resultDtos = append(resultDtos, innerResults...)
			}

			if innerMandatory {
				if !innerPassed {
					passed = false
				}
			} else {
				if innerPassed {
					passedOptionalCount += 1
				}
			}

			points += innerPoints
			dto.Childs = append(dto.Childs, &innerDto)
		}

		if ci.GroupDetail.Choice {
			if passedOptionalCount < int(ci.GroupDetail.ChooseMin) {
				passed = false
			}
		}

		if ci.Mandatory {
			if points < float64(ci.PointsMin) {
				passed = false
			}
		}
	default:
		panic(fmt.Sprintf("unexpected enums.CourseItemTypeEnum: %#v", ci.Type))
	}

	points = utils.RoundToEven(points, 2)
	dto.Passed = passed
	dto.Points = points
	dto.Results = resultDtos

	if !ci.AllowNegative {
		points = max(points, 0)
	}
	if !ci.IncludeInResults && !forceInclude {
		points = 0
	}

	return dto, points, passed, ci.Mandatory, resultDtos
}
