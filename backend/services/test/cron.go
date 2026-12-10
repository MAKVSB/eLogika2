package services_test

import (
	"fmt"
	"log"
	"time"

	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/utils"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// FinishActiveTests finishes online tests whose time ran out without the student submitting.
//
// Each instance is processed in its own transaction, so one instance that fails (e.g. its
// course item was deleted) is logged and skipped instead of rolling back the whole batch and
// leaving every other expired test ACTIVE.
func (ts testService) FinishActiveTests() {
	var instanceIDs []uint
	if err := initializers.DB.
		Model(&models.TestInstance{}).
		Where("state = ?", enums.TestInstanceStateActive).
		Where("ends_at < ?", time.Now().Add(time.Minute)).
		Pluck("id", &instanceIDs).Error; err != nil {
		log.Printf("FinishActiveTests: failed to list active tests: %v", err)
		return
	}

	for _, instanceID := range instanceIDs {
		if err := utils.Transaction(initializers.DB, func(tx *gorm.DB) error {
			var testInstance *models.TestInstance
			if err := tx.
				Where("state = ?", enums.TestInstanceStateActive).
				Preload("CourseItem").
				First(&testInstance, instanceID).Error; err != nil {
				return err
			}
			if testInstance.CourseItem == nil {
				return fmt.Errorf("course item %d not found", testInstance.CourseItemID)
			}

			testInstance.State = enums.TestInstanceStateFinished
			testInstance.EndedAt = testInstance.EndsAt

			// Saved before evaluating and repicking: RepickAllResults reads the instance state
			// from the DB and skips ACTIVE tests, so repicking first left this attempt out.
			if err := tx.Omit(clause.Associations).Save(&testInstance).Error; err != nil {
				return err
			}

			if _, _, err := ts.EvaluateInstance(tx, testInstance.ID, nil, true); err != nil {
				return err
			}

			return ts.courseItemSrv.RepickAllResults(tx, testInstance.CourseItem.CourseID, testInstance.ParticipantID)
		}); err != nil {
			log.Printf("FinishActiveTests: failed to finish test instance %d: %v", instanceID, err)
		}
	}
}

// ExpireReadyTests marks online tests that were never started as expired once their term ended.
// Like FinishActiveTests, each instance is handled in its own transaction.
func (ts testService) ExpireReadyTests() {
	var instanceIDs []uint
	if err := initializers.DB.
		Model(&models.TestInstance{}).
		Where("term_id IN (?)", initializers.DB.
			Model(&models.Term{}).
			Select("id").
			Where("active_to < ?", time.Now().Add(5*time.Minute))).
		Where("state = ?", enums.TestInstanceStateReady).
		Where("form = ?", enums.TestInstanceFormOnline).
		Pluck("id", &instanceIDs).Error; err != nil {
		log.Printf("ExpireReadyTests: failed to list ready tests: %v", err)
		return
	}

	for _, instanceID := range instanceIDs {
		if err := utils.Transaction(initializers.DB, func(tx *gorm.DB) error {
			var testInstance *models.TestInstance
			if err := tx.
				Where("state = ?", enums.TestInstanceStateReady).
				Preload("CourseItem").
				First(&testInstance, instanceID).Error; err != nil {
				return err
			}
			if testInstance.CourseItem == nil {
				return fmt.Errorf("course item %d not found", testInstance.CourseItemID)
			}

			testInstance.State = enums.TestInstanceStateExpired
			if err := tx.Omit(clause.Associations).Save(&testInstance).Error; err != nil {
				return err
			}

			return ts.courseItemSrv.RepickAllResults(tx, testInstance.CourseItem.CourseID, testInstance.ParticipantID)
		}); err != nil {
			log.Printf("ExpireReadyTests: failed to expire test instance %d: %v", instanceID, err)
		}
	}
}
