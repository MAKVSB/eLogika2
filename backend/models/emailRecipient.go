package models

import (
	"time"

	"elogika.vsb.cz/backend/modules/common/enums"
)

type EmailRecipientEvent struct {
	Time    time.Time `json:"time"`
	Message string    `json:"message"`
}

type EmailRecipient struct {
	CommonModel
	ID        uint      `gorm:"primarykey"`
	CreatedAt time.Time ``
	UpdatedAt time.Time `gorm:"autoUpdateTime"`

	MessageID    uint                       `gorm:"not null"`
	RecipientID  uint                       ``
	EmailAddress string                     ``
	Status       enums.EmailQueueStatusEnum `gorm:"default:'PENDING';index"` // pending, processing, sent, failed

	LastSendAttempt *time.Time            `gorm:"index"`
	RetryCount      int                   `gorm:"default:0"`
	EventLog        []EmailRecipientEvent `gorm:"serializer:json"`

	Message   *EmailMessage ``
	Recipient *User         `gorm:"foreignKey:RecipientID"`
}

func (EmailRecipient) TableName() string {
	return "email_recipients"
}
