package helpers

import (
	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"gorm.io/gorm"
)

func CreateInstance(
	dbRef *gorm.DB,
	testId uint,
	participantId uint,
	form enums.TestInstanceFormEnum,
) (*models.TestInstance, *common.ErrorResponse) {
	var existingTestInstance []*models.TestInstance
	if err := dbRef.
		Where("test_id = ?", testId).
		Where("participant_id = ?", participantId).
		Find(&existingTestInstance).Error; err != nil {
		return nil, &common.ErrorResponse{
			Code:    500,
			Message: "Failed to create test instance",
			Details: err.Error(),
		}
	}

	if len(existingTestInstance) != 0 {
		return existingTestInstance[0], &common.ErrorResponse{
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
