package helpers

import (
	"time"

	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/utils"
	"github.com/gin-gonic/gin"
)

func GetFilesTokenFromInstance(c *gin.Context, userId uint, testInstance *models.TestInstance, isTutor bool) (string, *common.ErrorResponse) {
	var files []*models.File
	for _, f := range testInstance.RecognizerFiles {
		files = append(files, f.File)
	}
	for _, q := range testInstance.Questions {
		if q.TestQuestion != nil {
			if q.TestQuestion.Question != nil {
				files = append(files, q.TestQuestion.Question.ContentFiles...)
			}
			if isTutor {
				for _, oa := range q.TestQuestion.OpenAnswers {
					files = append(files, oa.ContentFiles...)
					files = append(files, oa.ExplanationFiles...)
				}
			}
		}
		for _, qa := range q.Answers {
			if qa.TestQuestionAnswer != nil && qa.TestQuestionAnswer.Answer != nil {
				files = append(files, qa.TestQuestionAnswer.Answer.ContentFiles...)
				if isTutor {
					files = append(files, qa.TestQuestionAnswer.Answer.ExplanationFiles...)
				}
			}
		}
	}

	return utils.GetFilesTokenCustomDuration(c, userId, files, time.Minute)
}
