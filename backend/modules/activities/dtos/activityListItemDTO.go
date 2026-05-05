package dtos

import (
	"time"

	"elogika.vsb.cz/backend/models"
)

type ActivityListItemDTO struct {
	ID          uint                   `json:"id"`
	CreatedAt   time.Time              `json:"createdAt"`
	UpdatedAt   time.Time              `json:"updatedAt"`
	Participant ActivityParticipantDTO `json:"participant"`
	Term        string                 `json:"term"`
	Points      float64                `json:"points"`
	Final       bool                   `json:"final"`
}

func (m ActivityListItemDTO) From(d *models.ActivityInstance) ActivityListItemDTO {
	dto := ActivityListItemDTO{
		ID:          d.ID,
		CreatedAt:   d.CreatedAt,
		UpdatedAt:   d.UpdatedAt,
		Participant: ActivityParticipantDTO{}.From(d.Participant),
		Term:        d.Term.Name,
		Points:      d.Result.PointsTotal,
		Final:       d.Result.Final,
	}

	return dto
}
