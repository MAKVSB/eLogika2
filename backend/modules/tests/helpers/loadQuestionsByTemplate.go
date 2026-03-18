package helpers

import (
	"fmt"
	"slices"

	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"gorm.io/gorm"
)

type Answer struct {
	ID          uint `gorm:"primarykey"`
	TimeToSolve int  `` // Time it takes to check the correctness of the answer
	Correct     bool `` // If answer is true
}

type QuestionAnswer struct {
	QuestionID uint ``
	AnswerID   uint ``

	Answer *Answer ``
}

type TMPQ struct {
	ID             uint                     `json:"id"`
	Title          string                   `json:"title"`
	TimesUsed      uint                     `json:"-"`
	Answers        []QuestionAnswer         `json:"-" gorm:"foreignKey:QuestionID"`
	QuestionFormat enums.QuestionFormatEnum `json:"questionFormat"`
}

type GeneratorCacheBlockSegment struct {
	ReqQuestionCount uint    `json:"reqQuestionCount"` // Requested number of questions
	QuestionPool     []*TMPQ `json:"questionPool"`     // Pool to pick questions from
}

type GeneratorCacheBlock struct {
	BlockData *models.TemplateBlock        `json:"-"`
	Segments  []GeneratorCacheBlockSegment `json:"segments"`
}

type GeneratorCache struct {
	Blocks []GeneratorCacheBlock `json:"blocks"`
}

func LoadQuestionsByTemplate(template *models.Template, courseItem *models.CourseItem) (*GeneratorCache, *common.ErrorResponse) {
	generatorCache := GeneratorCache{}

	globalQuestionQuery := initializers.DB.
		Model(models.Question{}).
		Select("questions.*").
		Where("active = ?", true).
		InnerJoins("CourseLink", initializers.DB.Where("CourseLink.course_id = ?", template.CourseID)).
		Where("question_type = ?", courseItem.TestDetail.TestType)

	if courseItem.ManagedBy == enums.CourseUserRoleGarant {
		// Course item owned by garant, so picking only questions managed by garant
		globalQuestionQuery = globalQuestionQuery.
			Where("managed_by = ?", enums.CourseUserRoleGarant)
	} else {
		// Owned by tutor so picking only his questions
		globalQuestionQuery = globalQuestionQuery.
			Where("managed_by = ?", enums.CourseUserRoleTutor).
			Where("created_by_id = ?", courseItem.CreatedById)
	}

	// Load all possible questions into memory
	for _, blockData := range template.Blocks {
		blockQuestionQuery := globalQuestionQuery.
			Session(&gorm.Session{}).
			Where("question_format = ?", blockData.QuestionFormat)

		// If not an open formatted question, load available answers
		if blockData.QuestionFormat == enums.QuestionFormatTest {
			blockQuestionQuery = blockQuestionQuery.Preload("Answers", func(db *gorm.DB) *gorm.DB {
				return db.Select("id", "question_id", "answer_id")
			}).Preload("Answers.Answer", func(db *gorm.DB) *gorm.DB {
				return db.Select("id", "time_to_solve", "correct")
			})
			blockQuestionQuery = blockQuestionQuery.Where("answer_count > ?", blockData.AnswerCount)
		}
		// TODO Requested question difficulty
		// blockQuestionQuery = blockQuestionQuery.Where("difficulty BETWEEN ? AND ?", blockData.difficultyFrom, blockData.diffitultyTo).

		generatorCacheBlock := GeneratorCacheBlock{
			BlockData: blockData,
			Segments:  make([]GeneratorCacheBlockSegment, 0),
		}
		for _, segmentData := range blockData.Segments {
			segmentQuery := blockQuestionQuery.Session(&gorm.Session{})

			// Filter by chapter
			if segmentData.ChapterID != nil {
				segmentQuery = segmentQuery.Where("CourseLink.chapter_id = ?", *segmentData.ChapterID)

				// Filter by category
				if segmentData.CategoryID != nil {
					segmentQuery = segmentQuery.Where("CourseLink.category_id = ?", segmentData.CategoryID)
				}
			}

			var pickedQuestions []*TMPQ
			// Filter by switch
			switch segmentData.FilterBy {
			case enums.CategoryFilterALL:
				if err := segmentQuery.Model(models.Question{}).Find(&pickedQuestions).Error; err != nil {
					return nil, &common.ErrorResponse{
						Code:    404,
						Message: "Failed to fetch questions",
						Details: err.Error(),
					}
				}
			case enums.CategoryFilterQ:
				// Add hand picked questions
				handpickedQuery := blockQuestionQuery.Session(&gorm.Session{})
				segmentQuestionGroups := make([]uint, len(segmentData.Questions))
				for q_ind, q := range segmentData.Questions {
					segmentQuestionGroups[q_ind] = q.ID
				}
				if err := handpickedQuery.Where("question_group_id IN (?)", segmentQuestionGroups).Find(&pickedQuestions).Error; err != nil {
					return nil, &common.ErrorResponse{
						Code:    404,
						Message: "Failed to fetch questions",
						Details: err.Error(),
					}
				}
			case enums.CategoryFilterS:
				var allQuestions []models.Question
				if err := segmentQuery.Select("questions.id").Preload("CourseLink.Steps").Find(&allQuestions).Error; err != nil {
					return nil, &common.ErrorResponse{
						Code:    404,
						Message: "Failed to fetch questions",
						Details: err.Error(),
					}
				}

				for _, q := range allQuestions {
					if QuestionMeetsStepsRequirements(q, segmentData.Steps, *segmentData.StepsMode) {
						pickedQuestions = append(pickedQuestions, &TMPQ{
							ID:             q.ID,
							Title:          q.Title,
							TimesUsed:      0,
							Answers:        convertAnswers(q.Answers),
							QuestionFormat: q.QuestionFormat,
						})
					}
				}
			case enums.CategoryFilterSQOR:
				// Add hand picked questions
				handpickedQuery := blockQuestionQuery.Session(&gorm.Session{})
				segmentQuestionGroups := make([]uint, len(segmentData.Questions))
				for q_ind, q := range segmentData.Questions {
					segmentQuestionGroups[q_ind] = q.ID
				}
				if err := handpickedQuery.Where("question_group_id IN (?)", segmentQuestionGroups).Find(&pickedQuestions).Error; err != nil {
					return nil, &common.ErrorResponse{
						Code:    404,
						Message: "Failed to fetch questions",
						Details: err.Error(),
					}
				}

				// All questions passing chapter&category&steps
				var allQuestions []models.Question
				if err := segmentQuery.Select("questions.id").Preload("CourseLink.Steps").Find(&allQuestions).Error; err != nil {
					return nil, &common.ErrorResponse{
						Code:    404,
						Message: "Failed to fetch questions",
						Details: err.Error(),
					}
				}

				for _, q := range allQuestions {
					if QuestionMeetsStepsRequirements(q, segmentData.Steps, *segmentData.StepsMode) && !slices.ContainsFunc(pickedQuestions, func(jt *TMPQ) bool {
						return jt.ID == q.ID
					}) {
						pickedQuestions = append(pickedQuestions, &TMPQ{
							ID:             q.ID,
							Title:          q.Title,
							QuestionFormat: q.QuestionFormat,
							TimesUsed:      0,
							Answers:        convertAnswers(q.Answers),
						})
					}
				}
			default:
				panic(fmt.Sprintf("unexpected enums.CategoryFilterEnum: %#v", segmentData.FilterBy))
			}

			generatorCacheBlock.Segments = append(generatorCacheBlock.Segments, GeneratorCacheBlockSegment{
				ReqQuestionCount: segmentData.QuestionCount,
				QuestionPool:     pickedQuestions,
			})
		}
		generatorCache.Blocks = append(generatorCache.Blocks, generatorCacheBlock)
	}

	return &generatorCache, nil
}

func convertAnswers(answers []models.QuestionAnswer) []QuestionAnswer {
	newAnswers := make([]QuestionAnswer, len(answers))
	for i, answer := range answers {
		newAnswers[i] = QuestionAnswer{
			QuestionID: answer.QuestionID,
			AnswerID:   answer.AnswerID,
			Answer: &Answer{
				ID:          answer.Answer.ID,
				TimeToSolve: answer.Answer.TimeToSolve,
				Correct:     answer.Answer.Correct,
			},
		}
	}
	return newAnswers
}
