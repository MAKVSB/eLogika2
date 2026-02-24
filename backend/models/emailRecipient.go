package models

import (
	"time"

	"elogika.vsb.cz/backend/modules/common/enums"
)

type EmailRecipientEvent struct {
	Time    time.Time
	Code    int
	Message int
}

type EmailRecipient struct {
	CommonModel
	ID        uint      `gorm:"primarykey"`
	CreatedAt time.Time ``

	TemplateID      uint                       `gorm:"not null"`
	RecipientUserID uint                       ``
	EmailAddress    string                     ``
	Status          enums.EmailQueueStatusEnum `gorm:"default:'PENDING';index"` // pending, processing, sent, failed

	LastSendAttempt *time.Time            `gorm:"index"`
	RetryCount      int                   `gorm:"default:0"`
	EventLog        []EmailRecipientEvent `gorm:"serializer:json"`
}
