package dtos

import (
	"time"

	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common/enums"
)

type TestInstanceDTO struct {
	ID       uint `json:"id"`
	CourseID uint `json:"courseId"`

	State     enums.TestInstanceStateEnum `json:"state"`
	StartedAt *time.Time                  `json:"startedAt,omitempty"`
	EndedAt   *time.Time                  `json:"endedAt,omitempty"`
	EndsAt    *time.Time                  `json:"endsAt,omitempty"`

	Group string `json:"group"`

	Questions     []TestInstanceQuestionDTO `json:"questions"`
	QuestionCount uint                      `json:"questionCount"`
	TimeLimit     uint                      `json:"timeLimit"`

	Participant       TestParticipantDTO `json:"participant"`
	Points            float64            `json:"points"`
	PointsFinal       bool               `json:"pointsFinal"`
	PointsMin         float64            `json:"pointsMin"`
	PointsMax         float64            `json:"pointsMax"`
	BonusPoints       float64            `json:"bonusPoints"`
	BonusPointsReason string             `json:"bonusPointsReason"`
	AutoBonusPoints   float64            `json:"autoBonusPoints"`
	PointsTotal       float64            `json:"pointsTotal"`
	FilesToken        string             `json:"filesToken"`

	ShowContent     bool `json:"showContent"`
	ShowCorrectness bool `json:"showCorrectness"`

	RecognizerFiles []FileDTO `json:"recognizerFiles"`
	SessionToken    string    `json:"sessionToken"`
	SessionTokens   []string  `json:"sessionTokens"`
	RecordSession   bool      `json:"recordSession"`
}

func (m TestInstanceDTO) From(
	d *models.TestInstance,
	filesToken string,
	isTutor bool,
) TestInstanceDTO {
	showResults := false
	showCorrectness := d.CourseItem.TestDetail.ShowCorrectness
	showTestContent := false
	showLayout := d.CourseItem.TestDetail.IsPaper

	if d.State == enums.TestInstanceStateFinished {
		showTestContent = d.CourseItem.TestDetail.ShowTest
		showResults = true
	}

	if d.State == enums.TestInstanceStateActive {
		showTestContent = true
		showCorrectness = false
		showResults = false
		showLayout = true
	}

	if isTutor {
		showTestContent = true
		showCorrectness = true
		showResults = true
		showLayout = true
	}

	dto := TestInstanceDTO{
		ID:            d.ID,
		CourseID:      d.Test.CourseID,
		State:         d.State,
		StartedAt:     d.StartedAt,
		EndedAt:       d.EndedAt,
		EndsAt:        d.EndsAt,
		QuestionCount: uint(len(d.Questions)),
		TimeLimit:     d.CourseItem.TestDetail.TimeLimit,
		Participant:   TestParticipantDTO{}.From(d.Participant),
		Group:         d.Test.Group,
		SessionToken:  d.LastSessionToken,
		RecordSession: d.CourseItem.TestDetail.RRWeb,
		FilesToken:    filesToken,
	}

	if isTutor {
		dto.SessionTokens = d.SessionTokens
	}

	if showLayout || showTestContent {
		dto.Questions = make([]TestInstanceQuestionDTO, len(d.Questions))
		for q_i, q := range d.Questions {
			dto.Questions[q_i] = TestInstanceQuestionDTO{}.From(q, isTutor, showTestContent, showCorrectness, showResults)
		}
	}

	if showResults {
		dto.Points = d.Result.Points
		dto.PointsMax = float64(d.CourseItem.PointsMax)
		dto.PointsMin = float64(d.CourseItem.PointsMin)
		dto.PointsFinal = d.Result.Final
		dto.BonusPoints = d.Result.BonusPoints
		dto.BonusPointsReason = d.Result.BonusPointsReason
		dto.AutoBonusPoints = d.Result.AutoBonusPoints
		dto.PointsTotal = d.Result.PointsTotal
		dto.RecognizerFiles = make([]FileDTO, len(d.RecognizerFiles))

		for i_i, image := range d.RecognizerFiles {
			dto.RecognizerFiles[i_i] = FileDTO{}.From(image.File)
		}
	}

	dto.ShowContent = showTestContent
	dto.ShowCorrectness = showCorrectness

	return dto
}
