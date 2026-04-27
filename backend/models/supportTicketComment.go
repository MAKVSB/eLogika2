package models

import (
	"time"

	"gorm.io/gorm"
)

type SupportTicketComment struct {
	CommonModel
	ID          uint           `gorm:"primarykey"`
	CreatedAt   time.Time      `gorm:"notnull"`
	CreatedByID uint           `gorm:"notnull"`
	UpdatedAt   time.Time      `gorm:"autoUpdateTime;notnull"`
	DeletedAt   gorm.DeletedAt ``

	CreatedBy User `gorm:"notnull"`

	SupportTicketID uint           `gorm:"notnull"`
	Content         *TipTapContent `gorm:"serializer:json;type:varbinary(max)"` // The text of the answer
	ContentFiles    []*File        `gorm:"many2many:support_ticket_comment_content_files;"`
}
