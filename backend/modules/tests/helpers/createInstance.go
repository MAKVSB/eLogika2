package helpers

import (
	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"gorm.io/gorm"
)

// CreateInstance creates a test instance of testId for participantId, or returns the existing
// one with a 409 error if the participant already has an instance of that test.
//
// The existence check and the insert run in one transaction, and the check takes an update
// range lock (UPDLOCK, HOLDLOCK) on the matching test_instances rows. Without it, two
// concurrent requests (a double click in the tutor's "create instance" dialog) both saw no
// instance and both inserted one, duplicating the instance. There is no unique index on
// (test_id, participant_id) to catch this, so the lock is what serializes them.
func CreateInstance(
	dbRef *gorm.DB,
	testId uint,
	participantId uint,
	form enums.TestInstanceFormEnum,
) (*models.TestInstance, *common.ErrorResponse) {
	var testInstance *models.TestInstance
	var errResp *common.ErrorResponse
	if err := dbRef.Transaction(func(tx *gorm.DB) error {
		testInstance, errResp = createInstanceLocked(tx, testId, participantId, form)
		if errResp != nil {
			return errResp
		}
		return nil
	}); err != nil {
		if errResp != nil {
			return testInstance, errResp
		}
		return nil, &common.ErrorResponse{
			Code:    500,
			Message: "Failed to create test instance",
			Details: err.Error(),
		}
	}

	return testInstance, nil
}

func createInstanceLocked(
	dbRef *gorm.DB,
	testId uint,
	participantId uint,
	form enums.TestInstanceFormEnum,
) (*models.TestInstance, *common.ErrorResponse) {
	var existingIDs []uint
	if err := dbRef.
		Raw(`SELECT id FROM test_instances WITH (UPDLOCK, HOLDLOCK)
			WHERE test_id = ? AND participant_id = ? AND deleted_at IS NULL`, testId, participantId).
		Scan(&existingIDs).Error; err != nil {
		return nil, &common.ErrorResponse{
			Code:    500,
			Message: "Failed to create test instance",
			Details: err.Error(),
		}
	}

	if len(existingIDs) != 0 {
		var existingTestInstance *models.TestInstance
		if err := dbRef.First(&existingTestInstance, existingIDs[0]).Error; err != nil {
			return nil, &common.ErrorResponse{
				Code:    500,
				Message: "Failed to create test instance",
				Details: err.Error(),
			}
		}
		return existingTestInstance, &common.ErrorResponse{
			Code:    409,
			Message: "Instance already exists",
		}
	}

	var generatedTest *models.Test
	if err := dbRef.
		Preload("Questions").
		Preload("Questions.Answers").
		First(&generatedTest, testId).Error; err != nil {
		return nil, &common.ErrorResponse{
			Code:    404,
			Message: "Failed to fetch term",
			Details: err.Error(),
		}
	}

	testInstance := &models.TestInstance{
		State:         enums.TestInstanceStateReady,
		Form:          form,
		ParticipantID: participantId,
		TestID:        generatedTest.ID,
		TermID:        generatedTest.TermID,
		CourseItemID:  generatedTest.CourseItemID,
		Questions:     make([]*models.TestInstanceQuestion, 0),
	}

	for _, generatedTestQuestion := range generatedTest.Questions {
		testInstanceQuestion := &models.TestInstanceQuestion{
			TestQuestionID: generatedTestQuestion.ID,
			Answers:        make([]*models.TestInstanceQuestionAnswer, 0),
		}

		for _, generatedTestQuestionAnswer := range generatedTestQuestion.Answers {
			testInstanceQuestionAnswer := &models.TestInstanceQuestionAnswer{
				TestQuestionAnswerID: generatedTestQuestionAnswer.ID,
				Selected:             false,
			}

			testInstanceQuestion.Answers = append(testInstanceQuestion.Answers, testInstanceQuestionAnswer)
		}

		testInstance.Questions = append(testInstance.Questions, testInstanceQuestion)
	}

	// Add result object
	testInstance.Result = &models.CourseItemResult{
		Version:      0,
		CourseItemID: testInstance.CourseItemID,
		TermID:       testInstance.TermID,
		StudentID:    testInstance.ParticipantID,
	}

	if err := dbRef.Save(&testInstance).Error; err != nil {
		return nil, &common.ErrorResponse{
			Code:    500,
			Message: "Failed to create test instance",
			Details: err.Error(),
		}
	}

	return testInstance, nil
}
