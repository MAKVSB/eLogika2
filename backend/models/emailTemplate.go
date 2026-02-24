package models

import "time"

type EmailTemplate struct {
	CommonModel
	ID uint `gorm:"primarykey"`

	SenderUserID uint             `` // Kdo email vytvořil
	Subject      string           ``
	Body         string           ``
	ScheduledFor time.Time        `gorm:"index;default:current_timestamp"`
	Recipients   []EmailRecipient `gorm:"foreignKey:TemplateID"`
}
