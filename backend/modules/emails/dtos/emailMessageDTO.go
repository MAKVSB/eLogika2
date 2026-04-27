package dtos

import (
	"time"

	"elogika.vsb.cz/backend/models"
)

type EmailMessageDTO struct {
	ID           uint                `json:"id"`
	CreatedAt    time.Time           `json:"createdAt"`
	Sender       *EmailUserDTO       `json:"sender"`
	Subject      string              `json:"subject"`
	Body         string              `json:"body"`
	ScheduledFor time.Time           `json:"scheduledFor"`
	Recipients   []EmailRecipientDTO `json:"recipients"`
}

func (m EmailMessageDTO) From(d *models.EmailMessage) EmailMessageDTO {
	dto := EmailMessageDTO{
		ID:           d.ID,
		CreatedAt:    d.CreatedAt,
		Subject:      d.Subject,
		Body:         d.Body,
		ScheduledFor: d.ScheduledFor,
		Recipients:   make([]EmailRecipientDTO, len(d.Recipients)),
	}

	if d.Sender != nil {
		sender := EmailUserDTO{}.FromSender(d.Sender)
		dto.Sender = &sender
	}

	for i, r := range d.Recipients {
		dto.Recipients[i] = EmailRecipientDTO{}.From(r)
	}

	return dto
}
