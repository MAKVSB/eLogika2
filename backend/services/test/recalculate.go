package services_test

import (
	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common"
	"gorm.io/gorm"
)

// InstanceEvaluationChange reports one instance whose total changed during a recalculation,
// so the caller can notify the student.
type InstanceEvaluationChange struct {
	Instance     *models.TestInstance
	PointsBefore float64
	PointsAfter  float64
}

// RecalculateCourseItemTests reassigns the per-question maximum of every test of the course item
// from the item's current PointsMax, then re-evaluates every instance of those tests and repicks
// the results of every affected student.
func (ts testService) RecalculateCourseItemTests(
	dbRef *gorm.DB,
	courseItem *models.CourseItem,
	tutorId *uint,
) ([]InstanceEvaluationChange, *common.ErrorResponse) {
	var tests []*models.Test
	if err := dbRef.Unscoped().
		Preload("Questions").
		Where("course_item_id = ?", courseItem.ID).
		Find(&tests).Error; err != nil {
		return nil, &common.ErrorResponse{
			Code:    500,
			Message: "Failed to fetch tests of course item",
			Details: err.Error(),
		}
	}

	for _, test := range tests {
		ts.AssignMaxPointsPerQuestion(test, courseItem.PointsMax)

		for _, testQuestion := range test.Questions {
			if err := dbRef.
				Model(testQuestion).
				Update("QuestionIPoints", testQuestion.QuestionIPoints).Error; err != nil {
				return nil, &common.ErrorResponse{
					Code:    500,
					Message: "Failed to save max points of test question",
					Details: err.Error(),
				}
			}
		}
	}

	var instanceIDs []uint
	if err := dbRef.
		Model(&models.TestInstance{}).
		Where("course_item_id = ?", courseItem.ID).
		Pluck("id", &instanceIDs).Error; err != nil {
		return nil, &common.ErrorResponse{
			Code:    500,
			Message: "Failed to fetch test instances of course item",
			Details: err.Error(),
		}
	}

	changes := make([]InstanceEvaluationChange, 0)
	participantIDs := make([]uint, 0)
	seenParticipants := make(map[uint]bool)

	for _, instanceID := range instanceIDs {
		instance, pointsBefore, err := ts.EvaluateInstance(dbRef, instanceID, tutorId, true)
		if err != nil {
			return nil, err
		}

		if !seenParticipants[instance.ParticipantID] {
			seenParticipants[instance.ParticipantID] = true
			participantIDs = append(participantIDs, instance.ParticipantID)
		}

		pointsAfter := instance.Result.Points + instance.Result.BonusPoints
		if pointsAfter != pointsBefore {
			changes = append(changes, InstanceEvaluationChange{
				Instance:     instance,
				PointsBefore: pointsBefore,
				PointsAfter:  pointsAfter,
			})
		}
	}

	for _, participantID := range participantIDs {
		if err := ts.courseItemSrv.RepickAllResults(dbRef, courseItem.CourseID, participantID); err != nil {
			return nil, err
		}
	}

	return changes, nil
}
