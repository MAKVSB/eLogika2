package services_test

import (
	"encoding/json"
	"time"

	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"gorm.io/gorm"
)

type TestInstanceAnswerUpdateRequest struct {
	AnswerID uint `json:"id" binding:"required"`
	Selected bool `json:"selected" binding:"required"`
}

type TestInstanceQuestionUpdateRequest struct {
	QuestionID           uint                              `json:"id" binding:"required"`
	TextAnswer           *models.TipTapContent             `json:"textAnswer"`
	TextAnswerPercentage *float64                          `json:"textAnswerPercentage"` // Only for teacher endpoint
	TextAnswerReviewed   *bool                             `json:"textAnswerReviewed"`   // Deprecated: ignored, a tutor save always marks open answers as reviewed
	Answers              []TestInstanceAnswerUpdateRequest `json:"answers"`
}

func (ts testService) UpdateTestQuestion(
	dbRef *gorm.DB,
	testInstance *models.TestInstance,
	answerData *TestInstanceQuestionUpdateRequest,
	userId uint,
	isTutor bool,
) *common.ErrorResponse {
	// Get instance question from db
	var instanceQuestion *models.TestInstanceQuestion
	if err := dbRef.
		Where("test_instance_id = ?", testInstance.ID).
		Preload("Answers", func(db *gorm.DB) *gorm.DB {
			return db.Unscoped().
				InnerJoins("TestQuestionAnswer", dbRef.Unscoped()).
				InnerJoins("TestQuestionAnswer.Answer", dbRef.Unscoped())
		}).
		InnerJoins("TestQuestion").
		First(&instanceQuestion, answerData.QuestionID).Error; err != nil {
		return &common.ErrorResponse{
			Code:    404,
			Message: "Failed to fetch courseItem",
			Details: err.Error(),
		}
	}

	// Update anwers to db
	switch instanceQuestion.TestQuestion.QuestionFormat {
	case enums.QuestionFormatOpen:
		if isTutor {
			if answerData.TextAnswerPercentage != nil && *answerData.TextAnswerPercentage != instanceQuestion.TextAnswerPercentage {
				instanceQuestion.TextAnswerPercentage = *answerData.TextAnswerPercentage
				instanceQuestion.TextAnswerReviewedByID = &userId
			}
			if instanceQuestion.TextAnswerReviewedByID == nil {
				instanceQuestion.TextAnswerReviewedByID = &userId
			}
		} else {
			// Update only if request body contains data and hashes differ
			if answerData.TextAnswer != nil && (instanceQuestion.TextAnswer == nil || hashDiffer(answerData.TextAnswer, instanceQuestion.TextAnswer)) {
				instanceQuestion.TextAnswer = answerData.TextAnswer
			}
		}

		eventData, _ := json.Marshal(map[string]interface{}{
			"type":          instanceQuestion.TestQuestion.QuestionFormat,
			"questionId":    instanceQuestion.ID,
			"questionOrder": instanceQuestion.TestQuestion.Order,
			"textValue":     instanceQuestion.TextAnswer,
		})

		if err := dbRef.Save(&models.TestInstanceEvent{
			TestInstanceID: testInstance.ID,
			UserID:         userId,
			OccuredAt:      time.Now(),
			ReceivedAt:     time.Now(),
			EventSource:    enums.TestInstanceEventSourceServer,
			EventType:      enums.TestInstanceEventTypeAnswerChanged,
			EventData:      eventData,
			PageID:         "",
		}).Error; err != nil {
			return &common.ErrorResponse{
				Code:    500,
				Message: "Failed to save answers for question",
				Details: err.Error(),
			}
		}
	case enums.QuestionFormatTest:
		for _, ra := range answerData.Answers {
			ta := findAnswer(instanceQuestion, ra.AnswerID)
			if ta == nil {
				return &common.ErrorResponse{
					Code:    500,
					Message: "Failed to find answer",
				}
			}

			if ta.Selected != ra.Selected {
				ta.Selected = ra.Selected

				if err := dbRef.Save(&ta).Error; err != nil {
					return &common.ErrorResponse{
						Code:    500,
						Message: "Failed to save answers for question",
						Details: err.Error(),
					}
				}

				eventData, _ := json.Marshal(map[string]interface{}{
					"type":          instanceQuestion.TestQuestion.QuestionFormat,
					"questionId":    instanceQuestion.ID,
					"questionOrder": instanceQuestion.TestQuestion.Order,
					"answerOrder":   ta.TestQuestionAnswer.Order,
					"answerId":      ta.ID,
					"boolvalue":     ta.Selected,
				})

				if err := dbRef.Save(&models.TestInstanceEvent{
					TestInstanceID: testInstance.ID,
					UserID:         userId,
					OccuredAt:      time.Now(),
					ReceivedAt:     time.Now(),
					EventSource:    enums.TestInstanceEventSourceServer,
					EventType:      enums.TestInstanceEventTypeAnswerChanged,
					EventData:      eventData,
					PageID:         "",
				}).Error; err != nil {
					return &common.ErrorResponse{
						Code:    500,
						Message: "Failed to save answers for question",
						Details: err.Error(),
					}
				}
			}
		}
	default:
		panic("Unknown question format")
	}

	// Run question evaluation
	blockSettings := findBlock(testInstance.Test, instanceQuestion.TestQuestion.BlockID)
	if blockSettings == nil {
		return &common.ErrorResponse{
			Code:    500,
			Message: "Failed to find question block settings",
		}
	}
	instanceQuestion.EarnedIPoints = ts.EvaluateInstanceQuestion(instanceQuestion, blockSettings)

	if err := dbRef.Save(&instanceQuestion).Error; err != nil {
		return &common.ErrorResponse{
			Code:    500,
			Message: "Failed to save answers for question",
			Details: err.Error(),
		}
	}

	return nil
}

func hashDiffer(newAnswer *models.TipTapContent, oldAnswer *models.TipTapContent) bool {
	newAnswerHash, newAnswerHashErr := newAnswer.Hash()
	oldAnswerHash, oldAnswerHashErr := oldAnswer.Hash()
	return newAnswerHashErr != nil || oldAnswerHashErr != nil || newAnswerHash != oldAnswerHash
}

func findBlock(test *models.Test, blockId uint) *models.TestBlock {
	for _, block := range test.Blocks {
		if block.ID == blockId {
			return &block
		}
	}

	return nil
}

func findAnswer(ti_q *models.TestInstanceQuestion, a_id uint) *models.TestInstanceQuestionAnswer {
	for _, ti_a := range ti_q.Answers {
		if ti_a.ID == a_id {
			return ti_a
		}
	}

	return nil
}
