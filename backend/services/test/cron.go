package services_test

import (
	"time"

	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/utils"
	"gorm.io/gorm"
)

func (ts testService) FinishActiveTests() {
	utils.Transaction(initializers.DB, func(tx *gorm.DB) error {
		var activeEndedTestInstances []*models.TestInstance
		tx.
			Where("state = ?", enums.TestInstanceStateActive).
			Where("ends_at < ?", time.Now().Add(time.Minute)).
			Preload("CourseItem").
			Find(&activeEndedTestInstances)

		for _, testInstance := range activeEndedTestInstances {
			testInstance.State = enums.TestInstanceStateFinished
			testInstance.EndedAt = testInstance.EndsAt

			_, _, err := ts.EvaluateInstance(tx, testInstance.ID, nil, true)
			if err != nil {
				return err
			}

			err = ts.courseItemSrv.RepickAllResults(tx, testInstance.CourseItem.CourseID, testInstance.ParticipantID)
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

func (ts testService) ExpireReadyTests() {
	utils.Transaction(initializers.DB, func(tx *gorm.DB) error {
		var readyTestInstances []*models.TestInstance
		tx.
			InnerJoins("Term", tx.Select("").Where("active_to < ?", time.Now().Add(5*time.Minute))).
			Where("state = ?", enums.TestInstanceStateReady).
			Where("form = ?", enums.TestInstanceFormOnline).
			Preload("CourseItem").
			Find(&readyTestInstances)

		for _, testInstance := range readyTestInstances {
			testInstance.State = enums.TestInstanceStateExpired

			err := ts.courseItemSrv.RepickAllResults(tx, testInstance.CourseItem.CourseID, testInstance.ParticipantID)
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
