package services_course_item

import (
	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/utils"
	"gorm.io/gorm"
)

func (cis courseItemService) ViewResults(
	dbRef *gorm.DB,
	courseId uint,
	studentId uint,
	courseItemId *uint,
	userId uint,
	userRole enums.CourseUserRoleEnum,
) (*CourseItemResult, *common.ErrorResponse) {
	// Get student studyForm
	var studentData models.CourseUser
	if err := dbRef.
		Model(&models.CourseUser{}).
		Where("user_id = ?", studentId).
		Where("course_id = ?", courseId).
		First(&studentData).Error; err != nil {
		return nil, &common.ErrorResponse{
			Code:    500,
			Message: "Failed to fetch student tutors",
			Details: err.Error(),
		}
	}

	rootFilters := func(db *gorm.DB) *gorm.DB {
		return db.
			Where("study_form = ?", studentData.StudyForm).
			Preload("Results", func(db *gorm.DB) *gorm.DB {
				return db.
					Where("student_id = ?", studentId).
					Where("selected = ?", true).
					Joins("TestInstance")
			})
	}

	var rootItem *models.CourseItem
	var err *common.ErrorResponse
	if courseItemId == nil {
		rootItem, err = cis.LoadTreeCourse(dbRef, courseId, userId, userRole, &rootFilters, &rootFilters)
	} else {
		rootItem, err = cis.LoadTree(dbRef, courseId, *courseItemId, userId, userRole, &rootFilters, &rootFilters)
	}
	if err != nil {
		return nil, err
	}

	return calculateResultRecursive(rootItem, studentId), nil
}

func clampNegative(points float64, allowNegative bool) float64 {
	if !allowNegative {
		return max(points, 0)
	}
	return points
}

func calculateResultRecursive(courseItem *models.CourseItem, studentId uint) *CourseItemResult {
	relevantResult := pickResult(courseItem.Results, courseItem.ID, courseItem.EvaluateByAttempt, studentId)
	if relevantResult != nil {
		points := clampNegative(relevantResult.PointsTotal, courseItem.AllowNegative)
		return &CourseItemResult{
			CourseItem:      courseItem,
			Points:          points,
			RequirementsMet: !courseItem.Mandatory || points >= float64(courseItem.PointsMin),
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
		itemResult.Points = clampNegative(itemResult.Points, courseItem.AllowNegative)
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
