package models

import (
	"time"
)

type EmailMessage struct {
	CommonModel
	ID        uint      `gorm:"primarykey"`
	CreatedAt time.Time ``

	SenderID     *uint             ``
	CourseID     *uint             ``
	ReplyTo      string            ``
	Subject      string            ``
	Body         string            ``
	ScheduledFor time.Time         `gorm:"index;default:current_timestamp"`
	Recipients   []*EmailRecipient `gorm:"foreignKey:MessageID"`

	Sender *User ``
}
