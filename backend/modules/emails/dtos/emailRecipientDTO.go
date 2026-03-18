package dtos

import (
	"time"

	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common/enums"
)

type EmailRecipientDTO struct {
	ID              uint                         `json:"id"`
	CreatedAt       time.Time                    `json:"createdAt"`
	RecipientId     uint                         `json:"recipientId"`
	Recipient       EmailUserDTO                 `json:"recipient"`
	Status          enums.EmailQueueStatusEnum   `json:"status"`
	LastSendAttempt *time.Time                   `json:"lastSendAttempt" validate:"optional"`
	RetryCount      int                          `json:"retryCount"`
	EventLog        []models.EmailRecipientEvent `json:"eventLog"`
}

func (m EmailRecipientDTO) From(d *models.EmailRecipient) EmailRecipientDTO {
	dto := EmailRecipientDTO{
		ID:              d.ID,
		CreatedAt:       d.CreatedAt,
		RecipientId:     d.RecipientID,
		Recipient:       EmailUserDTO{}.FromRecipient(d.Recipient, d.EmailAddress),
		Status:          d.Status,
		LastSendAttempt: d.LastSendAttempt,
		RetryCount:      d.RetryCount,
		EventLog:        d.EventLog,
	}

	return dto
}
