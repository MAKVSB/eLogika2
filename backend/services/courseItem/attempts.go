package services_course_item

import (
	"fmt"
	"math"

	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"gorm.io/gorm"
)

// Another special case where first is non-critical error value and second is critical error
func (r *CourseItemService) GetAttemptsLeft(
	dbRef *gorm.DB,
	courseId uint,
	courseItemId uint,
	studentId uint,
	term *models.Term, // Optional if want to check remaining for concrete term
) (int, *common.ErrorResponse, *common.ErrorResponse) {
	rootFilters := func(db *gorm.DB) *gorm.DB {
		return db.Preload("Results", func(db *gorm.DB) *gorm.DB {
			return db.
				Where("student_id = ?", studentId).
				Joins("INNER JOIN user_terms ON user_terms.user_id = student_id AND user_terms.term_id = course_item_results.term_id")
		})
	}
	courseItem, err := r.LoadTree(dbRef, courseId, courseItemId, studentId, enums.CourseUserRoleStudent, &rootFilters, &rootFilters)
	if err != nil {
		return 0, nil, err
	}

	attemptsLeft, errResources := r.checkFreeAttemptsRecursive(courseItem)

	if term != nil {
		termRelatedAttemptCount := r.countTermRelatedResults(courseItem, term.ID)
		termAttemptsLeft := int(term.Tries) - termRelatedAttemptCount
		if termAttemptsLeft < attemptsLeft {
			attemptsLeft = termAttemptsLeft
		}
	}

	if len(errResources) == 0 {
		return attemptsLeft, nil, nil
	} else {
		return attemptsLeft, &common.ErrorResponse{
			Code:    0,
			Message: "Not enough attempts",
			Resources: []common.ErrorResources{
				{
					ResourceType: "course_item",
					ResourceID:   courseItem.ID,
					ResourceData: courseItem.Name,
				},
			},
		}, nil
	}
}

func (r *CourseItemService) checkFreeAttemptsRecursive(
	courseItem *models.CourseItem,
) (int, []common.ErrorResources) {
	switch courseItem.Type {
	case enums.CourseItemTypeActivity, enums.CourseItemTypeTest:
		attemptsLeft := int(courseItem.MaxAttempts) - len(courseItem.Results)
		if attemptsLeft > 0 {
			return attemptsLeft, nil
		} else {
			return 0, []common.ErrorResources{
				{
					ResourceType: "course_item",
					ResourceID:   courseItem.ID,
					ResourceData: courseItem.Name,
				},
			}
		}
	case enums.CourseItemTypeGroup:
		var errResources []common.ErrorResources
		var minAttemptsLeft int = math.MaxInt64

		for _, innerCourseItem := range courseItem.Children {
			attemptsLeft, errRes := r.checkFreeAttemptsRecursive(innerCourseItem)
			errResources = append(errResources, errRes...)
			if attemptsLeft < minAttemptsLeft {
				minAttemptsLeft = attemptsLeft
			}
		}
		return minAttemptsLeft, errResources
	default:
		panic(fmt.Sprintf("unexpected enums.CourseItemTypeEnum: %#v", courseItem.Type))
	}
}

func (r *CourseItemService) countTermRelatedResults(
	courseItem *models.CourseItem,
	termId uint,
) int {
	related := 0
	for _, v := range courseItem.Results {
		if v.TermID == termId {
			related++
		}
	}

	for _, v := range courseItem.Children {
		related += r.countTermRelatedResults(v, termId)
	}
	return related
}
