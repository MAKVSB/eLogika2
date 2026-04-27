package services_test

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/modules/tests/helpers"
	"elogika.vsb.cz/backend/repositories"
	"elogika.vsb.cz/backend/utils"
	"gorm.io/gorm"
)

func (ts testService) GenerateTestUsers(
	dbRef *gorm.DB,
	courseId uint,
	templateId uint,
	courseItemId uint,
	termId uint,
	skipUsersWithInstance bool,
	generateAll bool,
	generateSelected []uint,
	generatingByUserID uint,
	forceUnique bool,
	form enums.TestInstanceFormEnum,
) *common.ErrorResponse {
	termRepo := repositories.NewTermRepository()

	// Load students
	modifier := func(db *gorm.DB) *gorm.DB {
		if !generateAll {
			return db.Where("user_id in ?", generateSelected)
		} else {
			return db
		}
	}
	joinedUsers, _, err := termRepo.ListJoinedStudents(dbRef, termId, &modifier, false, nil, skipUsersWithInstance, false)
	if err != nil {
		return err
	}

	// Load template
	templateRepo := repositories.NewTemplateRepository()
	template, err := templateRepo.GetTemplateByID(dbRef, courseId, templateId, nil, true, nil)
	if err != nil {
		return err
	}

	// Load questions into cache
	var courseItem *models.CourseItem
	if err := dbRef.
		Preload("TestDetail").
		First(&courseItem, courseItemId).Error; err != nil {
		return &common.ErrorResponse{
			Code:    404,
			Message: "Failed to fetch course item",
			Details: err.Error(),
		}
	}
	generatorCache, err := helpers.LoadQuestionsByTemplate(template, courseItem)
	if err != nil {
		return err
	}

	for _, ju := range joinedUsers {
		generatedTestID, err := ts.generateTest(
			dbRef,
			template,
			generatorCache,
			courseId,
			courseItem,
			termId,
			generatingByUserID,
			ju.User.FamilyName+" "+ju.User.FirstName,
			"",
			forceUnique,
		)
		if err != nil {
			return err
		}

		_, err = helpers.CreateInstance(
			dbRef,
			generatedTestID,
			ju.UserID,
			form,
		)
		if err != nil {
			return err
		}
	}
	return nil
}

func (ts testService) GenerateTestMulti(
	dbRef *gorm.DB,
	courseId uint,
	templateId uint,
	termId uint,
	generatingByUserID uint,
	generatingForUser string,
	courseItemId uint,
	count int,
	forceUnique bool,
) *common.ErrorResponse {
	templateRepo := repositories.NewTemplateRepository()
	template, err := templateRepo.GetTemplateByID(dbRef, courseId, templateId, nil, true, nil)
	if err != nil {
		return err
	}

	var courseItem *models.CourseItem
	if err := dbRef.
		Preload("TestDetail").
		First(&courseItem, courseItemId).Error; err != nil {
		return &common.ErrorResponse{
			Code:    404,
			Message: "Failed to fetch course item",
			Details: err.Error(),
		}
	}

	generatorCache, err := helpers.LoadQuestionsByTemplate(template, courseItem)
	if err != nil {
		return err
	}

	for var_i := range count {
		_, err := ts.generateTest(
			dbRef,
			template,
			generatorCache,
			courseId,
			courseItem,
			termId,
			generatingByUserID,
			generatingForUser,
			utils.IntToLabel(var_i),
			forceUnique,
		)
		if err != nil {
			return err
		}
	}

	return nil
}

func (ts testService) GenerateTestSingle(
	dbRef *gorm.DB,
	courseId uint,
	templateId uint,
	termId uint,
	generatingByUserID uint,
	generatingForUser string,
	courseItemId uint,
) (uint, *common.ErrorResponse) {
	templateRepo := repositories.NewTemplateRepository()
	template, err := templateRepo.GetTemplateByID(dbRef, courseId, templateId, nil, true, nil)
	if err != nil {
		return 0, err
	}

	var courseItem *models.CourseItem
	if err := dbRef.
		InnerJoins("TestDetail").
		First(&courseItem, courseItemId).Error; err != nil {
		return 0, &common.ErrorResponse{
			Code:    404,
			Message: "Failed to fetch course item",
			Details: err.Error(),
		}
	}

	generatorCache, err := helpers.LoadQuestionsByTemplate(template, courseItem)
	if err != nil {
		return 0, err
	}

	generatedTestID, err := ts.generateTest(
		dbRef,
		template,
		generatorCache,
		courseId,
		courseItem,
		termId,
		generatingByUserID,
		generatingForUser,
		"",
		false,
	)
	if err != nil {
		dbRef.Rollback() // TODO remove
		return 0, err
	}

	return generatedTestID, nil
}

func (ts testService) generateTest(
	dbRef *gorm.DB,
	template *models.Template,
	generatorCache *helpers.GeneratorCache,
	courseId uint,
	courseItem *models.CourseItem,
	termId uint,
	generatingByUserID uint,
	generatingForUser string,
	group string,
	forceUnique bool,
) (uint, *common.ErrorResponse) {
	maxTries := 3

	var errors []string
	for range maxTries {
		testQuestions, err := generateVariantQuestions(generatorCache, template.MixBlocks, template.MixEverything, forceUnique)
		if err != nil {
			errors = append(errors, err.Error())
			continue
		}

		variant := models.Test{
			CourseID:     courseId,
			Name:         generatingForUser + " (" + strconv.FormatInt(time.Now().UnixMicro(), 10) + ")",
			CreatedByID:  generatingByUserID,
			Blocks:       make([]models.TestBlock, len(template.Blocks)),
			Questions:    testQuestions,
			CourseItemID: courseItem.ID,
			TermID:       termId,
			Group:        group,
		}

		for tb_i, tb := range template.Blocks {
			variant.Blocks[tb_i] = models.TestBlock{
				ID:                    tb.ID,
				Title:                 tb.Title,
				ShowName:              tb.ShowName,
				Weight:                tb.Weight,
				WrongAnswerPercentage: tb.WrongAnswerPercentage,
				AllowEmptyAnswers:     tb.AllowEmptyAnswers,
			}
		}

		// Assign max points per question
		ts.AssignMaxPointsPerQuestion(&variant, courseItem.PointsMax)

		if err := dbRef.Save(&variant).Error; err != nil {
			return 0, &common.ErrorResponse{
				Code:    500,
				Message: "Failed to save generated test",
				Details: err.Error(),
			}
		}

		return variant.ID, nil
	}

	return 0, &common.ErrorResponse{
		Code:    500,
		Message: "Failed to generate test variants",
		Details: "Not enough questions in question pool in " + strconv.Itoa(maxTries) + " tries. (" + strings.Join(errors, ",") + ")",
	}
}

func generateVariantQuestions(generatorCache *helpers.GeneratorCache, mixBlocks bool, mixEverything bool, forceUnique bool) ([]*models.TestQuestion, error) {
	variantQuestionIDs := []uint{}

	blockedQuestions := make([][]*models.TestQuestion, 0)

	order := uint(1)

	for b_i, block := range generatorCache.Blocks {
		blockQuestions := make([]*models.TestQuestion, 0)

		for s_i, segment := range block.Segments {
			segment.QuestionPool = utils.Shuffle(segment.QuestionPool)
			sortQuestionCandidates(segment.QuestionPool)

			succesfullyPickedQuestionCount := 0
			for q := 0; q < len(segment.QuestionPool); q++ {
				if succesfullyPickedQuestionCount < int(segment.ReqQuestionCount) {
					if slices.ContainsFunc(variantQuestionIDs, func(qID uint) bool {
						return qID == segment.QuestionPool[q].ID
					}) {
						continue
					}

					if forceUnique && segment.QuestionPool[q].TimesUsed != 0 {
						continue
					}

					pickedQuestion := &models.TestQuestion{
						Order:          order,
						BlockID:        block.BlockData.ID,
						QuestionID:     segment.QuestionPool[q].ID,
						QuestionFormat: segment.QuestionPool[q].QuestionFormat,
					}

					if segment.QuestionPool[q].QuestionFormat == enums.QuestionFormatTest {
						pickedAnswers, err := pickRandomAnswers(int(block.BlockData.AnswerCount), segment.QuestionPool[q].Answers, block.BlockData.AnswerDistribution)
						if err != nil {
							continue
						}
						pickedQuestion.Answers = *pickedAnswers
					}

					order++

					segment.QuestionPool[q].TimesUsed++
					succesfullyPickedQuestionCount++
					variantQuestionIDs = append(variantQuestionIDs, segment.QuestionPool[q].ID)
					blockQuestions = append(blockQuestions, pickedQuestion)
				} else {
					break
				}
			}

			if succesfullyPickedQuestionCount != int(segment.ReqQuestionCount) {
				return nil, errors.New("(block: " + strconv.Itoa(b_i) + ", segment: " + strconv.Itoa(s_i) + ")")
			}
		}

		if block.BlockData.MixInsideBlock {
			blockQuestions = utils.Shuffle(blockQuestions)
		}

		blockedQuestions = append(blockedQuestions, blockQuestions)
	}

	if mixBlocks {
		blockedQuestions = utils.Shuffle(blockedQuestions)
	}

	variantQuestions := make([]*models.TestQuestion, 0)

	for _, questionsInBlock := range blockedQuestions {
		variantQuestions = append(variantQuestions, questionsInBlock...)
	}

	if mixEverything {
		variantQuestions = utils.Shuffle(variantQuestions)
	}

	for vq_i, vq := range variantQuestions {
		vq.Order = uint(vq_i)
	}

	return variantQuestions, nil
}

func pickRandomAnswers(reqAnswerCount int, allAnswers []helpers.QuestionAnswer, distribution enums.AnswerDistributionEnum) (*[]*models.TestQuestionAnswer, error) {
	pickedAnswers := make([]*models.TestQuestionAnswer, 0)

	// Prepare searching data
	var remainingIncorrect int
	var remainingCorrect int
	var remainingRandom int
	order := uint(1)

	switch distribution {
	case enums.AnswerDistributionExactlyOneCorrect:
		remainingIncorrect = max(reqAnswerCount-1, 0)
		remainingCorrect = 1
		remainingRandom = 0
	case enums.AnswerDistributionMinimumOneCorrect:
		remainingIncorrect = 0
		remainingCorrect = 1
		remainingRandom = max(reqAnswerCount-1, 0)
	case enums.AnswerDistributionMinimumOneCorrectOneIncorrect:
		remainingIncorrect = 1
		remainingCorrect = 1
		remainingRandom = max(reqAnswerCount-2, 0)
	default:
		panic(fmt.Sprintf("unexpected enums.AnswerDistributionEnum: %#v", distribution))
	}

	//Shuffle all answers
	allAnswers = utils.Shuffle(allAnswers)

	//Loop over and pick
	for _, a := range allAnswers {
		if a.Answer.Correct {
			if remainingCorrect > 0 {
				remainingCorrect -= 1
				pickedAnswers = append(pickedAnswers, &models.TestQuestionAnswer{
					AnswerID: a.Answer.ID,
					Order:    order,
				})
				order++
			} else if remainingRandom > 0 {
				remainingRandom -= 1
				pickedAnswers = append(pickedAnswers, &models.TestQuestionAnswer{
					AnswerID: a.Answer.ID,
					Order:    order,
				})
				order++
			}
		} else {
			if remainingIncorrect > 0 {
				remainingIncorrect -= 1
				pickedAnswers = append(pickedAnswers, &models.TestQuestionAnswer{
					AnswerID: a.Answer.ID,
					Order:    order,
				})
				order++
			} else if remainingRandom > 0 {
				remainingRandom -= 1
				pickedAnswers = append(pickedAnswers, &models.TestQuestionAnswer{
					AnswerID: a.Answer.ID,
					Order:    order,
				})
				order++
			}
		}

		if remainingCorrect == 0 && remainingIncorrect == 0 && remainingRandom == 0 {
			break
		}
	}

	if remainingCorrect == 0 && remainingIncorrect == 0 && remainingRandom == 0 {
		for pa_i, pa := range pickedAnswers {
			pa.Order = uint(pa_i)
		}
		return &pickedAnswers, nil
	} else {
		return nil, errors.New("not enough answers to pick from")
	}
}

func sortQuestionCandidates(arr []*helpers.TMPQ) []*helpers.TMPQ {
	slices.SortFunc(arr, func(a, b *helpers.TMPQ) int {
		return int(a.TimesUsed - b.TimesUsed)
	})
	return arr
}
