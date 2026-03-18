package crons

import (
	"time"

	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/repositories"
	services_course_item "elogika.vsb.cz/backend/services/courseItem"
	services_test "elogika.vsb.cz/backend/services/test"
	"elogika.vsb.cz/backend/utils"
	"gorm.io/gorm"
)

func FinishActiveTests() {
	utils.Transaction(initializers.DB, func(tx *gorm.DB) error {
		var activeEndedTestInstances []*models.TestInstance
		tx.
			Where("state = ?", enums.TestInstanceStateActive).
			Where("ends_at < ?", time.Now().Add(time.Minute)).
			Preload("CourseItem").
			Find(&activeEndedTestInstances)

		testSrv := services_test.NewTestService(repositories.NewTestRepository())
		courseItemSrv := services_course_item.NewCourseItemService(repositories.NewCourseItemRepository())

		for _, testInstance := range activeEndedTestInstances {
			testInstance.State = enums.TestInstanceStateFinished
			testInstance.EndedAt = testInstance.EndsAt

			err := testSrv.EvaluateInstance(tx, testInstance.ID, nil, true)
			if err != nil {
				return err
			}

			err = courseItemSrv.RepickAllResults(tx, testInstance.CourseItem.CourseID, testInstance.ParticipantID)
			if err != nil {
				return err
			}

			if err := tx.Save(&testInstance).Error; err != nil {
				return err
			}
		}
		return nil
	})
}
