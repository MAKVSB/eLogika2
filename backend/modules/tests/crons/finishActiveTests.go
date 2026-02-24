package crons

import (
	"time"

	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/repositories"
	services_course_item "elogika.vsb.cz/backend/services/courseItem"
	services_test "elogika.vsb.cz/backend/services/test"
)

func FinishActiveTests() {
	var activeEndedTestInstances []*models.TestInstance
	initializers.DB.
		Preload("CourseItem").
		Where("state = ?", enums.TestInstanceStateActive).
		Where("ends_at < ?", time.Now().Add(time.Minute)).
		Find(&activeEndedTestInstances)

	testService := services_test.NewTestService(repositories.NewTestRepository())

	for _, testInstance := range activeEndedTestInstances {
		transaction := initializers.DB.Begin()

		testInstance.State = enums.TestInstanceStateFinished
		err := testService.EvaluateInstance(transaction, testInstance.ID, nil, true)
		if err != nil {
			transaction.Rollback()
			continue
		}

		courseItemService := services_course_item.NewCourseItemService(repositories.NewCourseItemRepository())
		err = courseItemService.RepickAllResults(transaction, testInstance.CourseItem.CourseID, testInstance.ParticipantID)
		if err != nil {
			transaction.Rollback()
			continue
		}

		if err := transaction.Save(&testInstance).Error; err != nil {
			transaction.Rollback()
			continue
		}

		if err := transaction.Commit().Error; err != nil {
			transaction.Rollback()
			continue
		}
	}
}
