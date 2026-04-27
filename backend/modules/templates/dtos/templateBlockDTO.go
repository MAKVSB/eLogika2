package dtos

import (
	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common/enums"
)

type TemplateBlockDTO struct {
	ID                    uint                         `json:"id" binding:"required"`
	Title                 string                       `json:"title" binding:"required" validate:"min=1,max=100"`
	ShowName              bool                         `json:"showName"`
	DifficultyFrom        uint                         `json:"difficultyFrom" binding:"required"`
	DifficultyTo          uint                         `json:"difficultyTo" binding:"required"`
	Weight                uint                         `json:"weight" binding:"required"`
	QuestionFormat        enums.QuestionFormatEnum     `json:"questionFormat" binding:"required"`
	QuestionCount         uint                         `json:"questionCount" binding:"required"`
	AnswerCount           uint                         `json:"answerCount" binding:"required"`
	AnswerDistribution    enums.AnswerDistributionEnum `json:"answerDistribution" binding:"required"`
	WrongAnswerPercentage uint                         `json:"wrongAnswerPercentage" binding:"required"`
	MixInsideBlock        bool                         `json:"mixInsideBlock"`
	Segments              []TemplateBlockSegmentDTO    `json:"segments" binding:"required"`
	AllowEmptyAnswers     bool                         `json:"allowEmptyAnswers"`
	Deleted               bool                         `json:"deleted"`
}

func (TemplateBlockDTO) From(d *models.TemplateBlock) TemplateBlockDTO {
	dto := TemplateBlockDTO{
		ID:                    d.ID,
		Title:                 d.Title,
		ShowName:              d.ShowName,
		DifficultyFrom:        d.DifficultyFrom,
		DifficultyTo:          d.DifficultyTo,
		Weight:                d.Weight,
		QuestionFormat:        d.QuestionFormat,
		QuestionCount:         d.QuestionCount,
		AnswerCount:           d.AnswerCount,
		AnswerDistribution:    d.AnswerDistribution,
		WrongAnswerPercentage: d.WrongAnswerPercentage,
		MixInsideBlock:        d.MixInsideBlock,
		AllowEmptyAnswers:     d.AllowEmptyAnswers,
		Segments:              make([]TemplateBlockSegmentDTO, len(d.Segments)),
		Deleted:               false,
	}

	if d.DeletedAt.Valid {
		dto.Deleted = true
	}

	for i, segment := range d.Segments {
		dto.Segments[i] = TemplateBlockSegmentDTO{}.From(segment)
	}

	return dto
}
