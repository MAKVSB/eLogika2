package crons

import (
	"time"

	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/repositories"
	services_course_item "elogika.vsb.cz/backend/services/courseItem"
	"elogika.vsb.cz/backend/utils"
	"gorm.io/gorm"
)

func ExpireReadyTests() {
	utils.Transaction(initializers.DB, func(tx *gorm.DB) error {
		var readyTestInstances []*models.TestInstance
		tx.
			InnerJoins("Term", tx.Select("").Where("active_to < ?", time.Now().Add(5*time.Minute))).
			Where("state = ?", enums.TestInstanceStateReady).
			Where("form = ?", enums.TestInstanceFormOnline).
			Preload("CourseItem").
			Find(&readyTestInstances)

		courseItemSrv := services_course_item.NewCourseItemService(repositories.NewCourseItemRepository())

		for _, testInstance := range readyTestInstances {
			testInstance.State = enums.TestInstanceStateExpired

			err := courseItemSrv.RepickAllResults(tx, testInstance.CourseItem.CourseID, testInstance.ParticipantID)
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
