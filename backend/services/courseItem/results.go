package services_course_item

import (
	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/repositories"
	"elogika.vsb.cz/backend/utils"
	"gorm.io/gorm"
)

func (cis CourseItemService) ViewResultsStudent(dbRef *gorm.DB, courseId uint, studentId uint, courseItemId *uint) (*CourseItemResult, *common.ErrorResponse) {
	courseRepo := repositories.NewCourseRepository()

	tutorIds, err := courseRepo.GetStudentTutorIds(dbRef, courseId, studentId)
	if err != nil {
		return nil, err
	}

	rootFilters := func(db *gorm.DB) *gorm.DB {
		query := db.
			Where(
				"(created_by_role = ? and created_by_id in ?) or created_by_role = ?",
				enums.CourseUserRoleTutor,
				tutorIds,
				enums.CourseUserRoleGarant,
			)
		return query.Preload("Results", func(db *gorm.DB) *gorm.DB {
			return db.
				Where("student_id = ?", studentId).
				Where("selected = ?", true).
				Joins("TestInstance")
		})
	}

	var rootItem *models.CourseItem

	if courseItemId == nil {
		rootItem, err = cis.courseItemRepo.LoadTreeCourse(dbRef, courseId, &rootFilters, &rootFilters)
	} else {
		rootItem, err = cis.courseItemRepo.LoadTree(dbRef, courseId, *courseItemId, &rootFilters, &rootFilters)
	}
	if err != nil {
		return nil, err
	}

	return calculateResultRecursive(rootItem, studentId), nil
}

func (cis CourseItemService) ViewResultsTutor(dbRef *gorm.DB, courseId uint, studentId uint, courseItemId *uint, tutorId uint, tutorRole enums.CourseUserRoleEnum) (*CourseItemResult, *common.ErrorResponse) {
	var err *common.ErrorResponse
	rootFilters := func(db *gorm.DB) *gorm.DB {
		query := db

		switch tutorRole {
		case enums.CourseUserRoleGarant:
			query = query.Where(
				"created_by_role = ?",
				enums.CourseUserRoleGarant,
			)
		case enums.CourseUserRoleTutor:
			query = query.Where(
				"(created_by_role = ? and created_by_id = ?) or (created_by_role = ? and managed_by = ?)",
				enums.CourseUserRoleTutor,
				tutorId,
				enums.CourseUserRoleGarant,
				enums.CourseUserRoleTutor,
			)
		default:
			err = &common.ErrorResponse{
				Message: "Access to result not allowed",
			}
		}
		return query.Preload("Results", func(db *gorm.DB) *gorm.DB {
			return db.
				Where("student_id = ?", studentId).
				Where("selected = ?", true).
				Joins("TestInstance")
		})
	}
	if err != nil {
		return nil, err
	}

	var rootItem *models.CourseItem

	if courseItemId == nil {
		rootItem, err = cis.courseItemRepo.LoadTreeCourse(dbRef, courseId, &rootFilters, &rootFilters)
	} else {
		rootItem, err = cis.courseItemRepo.LoadTree(dbRef, courseId, *courseItemId, &rootFilters, &rootFilters)
	}
	if err != nil {
		return nil, err
	}

	return calculateResultRecursive(rootItem, studentId), nil
}

func calculateResultRecursive(courseItem *models.CourseItem, studentId uint) *CourseItemResult {
	relevantResult := pickResult(courseItem.Results, courseItem.ID, courseItem.EvaluateByAttempt, studentId)
	if relevantResult != nil {
		return &CourseItemResult{
			CourseItem:      courseItem,
			Points:          relevantResult.PointsTotal,
			RequirementsMet: !courseItem.Mandatory || relevantResult.PointsTotal >= float64(courseItem.PointsMin),
		}
	} else if len(courseItem.Children) != 0 {
		itemResult := &CourseItemResult{
			CourseItem:      courseItem,
			Points:          0,
			RequirementsMet: true,
		}
		optionalItemsCompleted := uint(0)

		// If type == "group", children are not empty
		for _, childCourseItem := range courseItem.Children {
			childResult := calculateResultRecursive(childCourseItem, studentId)
			// If not inner object requirements met, its parent reqiurements are also not met
			if !childResult.RequirementsMet {
				itemResult.RequirementsMet = false
			}
			if childCourseItem.IncludeInResults {
				itemResult.Points += childResult.Points
			}
			// If child is not mandatory and anyresult exists
			if !childCourseItem.Mandatory && childResult.Results != nil {
				optionalItemsCompleted++
			}
			itemResult.Children = append(itemResult.Children, childResult)
			itemResult.Results = append(itemResult.Results, childResult.Results...)
		}
		itemResult.Points = utils.Round(itemResult.Points, 2)
		itemResult.Points = min(itemResult.Points, float64(courseItem.PointsMax))

		// Minimum points not met
		if itemResult.Points < float64(courseItem.PointsMin) {
			itemResult.RequirementsMet = false
		}

		// Not enough optional items completed
		if courseItem.GroupDetail.Choice && optionalItemsCompleted < courseItem.GroupDetail.ChooseMin {
			itemResult.RequirementsMet = false
		}

		return itemResult
	} else {
		return &CourseItemResult{
			CourseItem:      courseItem,
			Points:          0,
			RequirementsMet: courseItem.PointsMin == 0 && !courseItem.Mandatory,
		}
	}
}
