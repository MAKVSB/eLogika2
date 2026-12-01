package services_test

import (
	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/utils"
	"gorm.io/gorm"
)

const IPointMultiplier = 100000 // Do not change. All results must be recalculated if changed

// #region Test

type TestEvaluatorBlock struct {
	Weight    float64
	Questions []*models.TestQuestion
}

func (ts testService) AssignMaxPointsPerQuestion(test *models.Test, maxPoints uint) {
	// Divide questions to blocks
	blockMap := make(map[uint]*TestEvaluatorBlock)
	for _, testBlock := range test.Blocks {
		blockMap[testBlock.ID] = &TestEvaluatorBlock{
			Weight: float64(testBlock.Weight) / 100,
		}
	}
	for _, testQuestion := range test.Questions {
		block, ok := blockMap[testQuestion.BlockID]
		if !ok {
			continue
		}
		block.Questions = append(block.Questions, testQuestion)
	}

	// Přepočet maxPoints na tisíciny
	maxPointsInt := int(maxPoints * IPointMultiplier)

	// Assign max points
	for _, block := range blockMap {
		questionCount := len(block.Questions)
		questionIPoints := int(float64(maxPointsInt) * block.Weight / float64(questionCount))
		remainder := int(float64(maxPointsInt)*block.Weight) - questionIPoints*questionCount

		for _, question := range block.Questions {
			question.QuestionIPoints = questionIPoints
			if remainder > 0 {
				question.QuestionIPoints++
				remainder--
			}
		}
	}
}

//#endregion

// #region Instance

// Returns data: new instance data, pointsOld, error
func (ts testService) EvaluateInstance(dbRef *gorm.DB, testInstanceId uint, tutorId *uint, forced bool) (*models.TestInstance, float64, *common.ErrorResponse) {
	var testInstance *models.TestInstance
	if err := dbRef.Unscoped().
		Preload("Questions", func(db *gorm.DB) *gorm.DB {
			return db.InnerJoins("TestQuestion").
				Preload("Answers", func(db *gorm.DB) *gorm.DB {
					return db.InnerJoins("TestQuestionAnswer").InnerJoins("TestQuestionAnswer.Answer")
				})
		}).
		InnerJoins("Result").
		InnerJoins("Test").
		InnerJoins("Term").
		Find(&testInstance, testInstanceId).Error; err != nil {
		return nil, 0, &common.ErrorResponse{
			Code:    404,
			Message: "Failed to fetch courseItem",
			Details: err.Error(),
		}
	}

	oldPoints := testInstance.Result.Points + testInstance.Result.BonusPoints

	// map blocks
	blockMap := make(map[uint]*models.TestBlock)
	for _, testBlock := range testInstance.Test.Blocks {
		blockMap[testBlock.ID] = &testBlock
	}

	blank := testInstance.StartedAt == nil || isTestInstanceBlank(testInstance)

	iPointsSum := 0
	final := true
	for _, question := range testInstance.Questions {
		if question.TestQuestion.QuestionFormat == enums.QuestionFormatOpen && question.TextAnswerReviewedByID == nil {
			final = false
		}

		if forced {
			if blank {
				question.EarnedIPoints = 0
			} else {
				question.EarnedIPoints = ts.EvaluateInstanceQuestion(question, blockMap[question.TestQuestion.BlockID])
			}
			if err := dbRef.Save(&question).Error; err != nil {
				return nil, 0, &common.ErrorResponse{
					Code:    500,
					Message: "Failed to save answers for question",
					Details: err.Error(),
				}
			}
		}

		iPointsSum += question.EarnedIPoints
	}

	testInstance.Result.Points = utils.Round(float64(iPointsSum)/IPointMultiplier, 2)
	testInstance.Result.Final = final
	testInstance.Result.UpdatedByID = tutorId
	testInstance.Result.PointsTotal = testInstance.Result.Points + testInstance.Result.BonusPoints

	if testInstance.StartedAt != nil {
		testInstance.Result.TargetTime = *testInstance.StartedAt
	} else {
		testInstance.Result.TargetTime = testInstance.CreatedAt
	}

	if err := dbRef.
		Save(&testInstance.Result).Error; err != nil {
		return nil, 0, &common.ErrorResponse{
			Code:    404,
			Message: "Failed to save result",
			Details: err.Error(),
		}
	}

	return testInstance, oldPoints, nil
}

// isTestInstanceBlank reports whether the student left every question untouched:
// no checkbox selected and no text written anywhere in the instance.
func isTestInstanceBlank(testInstance *models.TestInstance) bool {
	for _, question := range testInstance.Questions {
		switch question.TestQuestion.QuestionFormat {
		case enums.QuestionFormatOpen:
			if question.TextAnswer != nil {
				return false
			}
		case enums.QuestionFormatTest:
			for _, answer := range question.Answers {
				if answer.Selected {
					return false
				}
			}
		}
	}

	return true
}

func (ts testService) EvaluateInstanceQuestion(iq *models.TestInstanceQuestion, block *models.TestBlock) int {
	var earnedIpoints int

	questionIPoints := iq.TestQuestion.QuestionIPoints
	switch iq.TestQuestion.QuestionFormat {
	case enums.QuestionFormatOpen:
		earnedIpoints = int(float64(questionIPoints) * utils.ToPercentageFloat(iq.TextAnswerPercentage))
	case enums.QuestionFormatTest:
		total, correct, incorrect := ts.questionAnswersScore(iq.Answers, block.AllowEmptyAnswers)

		wrongAnswerPercentage := utils.ToPercentage(block.WrongAnswerPercentage)
		ratio := (correct - wrongAnswerPercentage*incorrect) / total
		earnedIpoints = int(float64(questionIPoints) * ratio)
	default:
		earnedIpoints = 0
	}

	// save here ?

	return earnedIpoints
}

func (ts testService) questionAnswersScore(answers []*models.TestInstanceQuestionAnswer, allowEmptyAnswers bool) (float64, float64, float64) {
	var numAnswers = float64(0)
	var numChecked = float64(0)
	var numCorrect = float64(0)
	var numIncorrect = float64(0)

	for _, qa := range answers {
		numAnswers++
		if qa.Selected {
			numChecked++
		}

		if qa.TestQuestionAnswer.Answer.Correct == qa.Selected {
			numCorrect++
		} else {
			numIncorrect++
		}
	}

	if allowEmptyAnswers && (numChecked == 0 || numChecked == numAnswers) {
		return numAnswers, 0, 0
	}

	return numAnswers, numCorrect, numIncorrect
}

//#endregion
