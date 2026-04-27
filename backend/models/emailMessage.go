package models

import (
	"time"

	"gorm.io/gorm"
)

type EmailMessage struct {
	CommonModel
	ID        uint           `gorm:"primarykey"`
	CreatedAt time.Time      `gorm:"notnull"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime;notnull;default:SYSUTCDATETIME()"`
	DeletedAt gorm.DeletedAt ``

	SenderID     *uint             ``
	CourseID     *uint             ``
	ReplyTo      string            `gorm:"notnull;size:50"`
	Subject      string            `gorm:"notnull;size:50"`
	Body         string            `gorm:"notnull"`
	ScheduledFor time.Time         `gorm:"index;default:current_timestamp;notnull"`
	Recipients   []*EmailRecipient `gorm:"foreignKey:MessageID"`

	Sender *User ``
}
