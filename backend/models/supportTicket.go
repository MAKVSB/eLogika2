package models

import (
	"time"

	"gorm.io/gorm"
)

type SupportTicket struct {
	CommonModel
	ID          uint           `gorm:"primarykey"`
	CreatedAt   time.Time      `gorm:"notnull"`
	CreatedByID uint           `gorm:"notnull"`
	UpdatedAt   time.Time      `gorm:"autoUpdateTime;notnull"`
	UpdatedByID *uint          `gorm:"notnull"`
	DeletedAt   gorm.DeletedAt ``
	DeletedByID *uint          ``

	CreatedBy User  `gorm:"notnull"`
	UpdatedBy *User ``
	DeletedBy *User ``

	// Real content
	Name         string         `gorm:"notnull;size:100"`
	Content      *TipTapContent `gorm:"serializer:json;type:varbinary(max)"` // The text of the answer
	ContentFiles []*File        `gorm:"many2many:support_ticket_content_files;"`
	URL          string         `gorm:"notnull"`

	Solved   bool                    `gorm:"notnull"`
	Comments []*SupportTicketComment ``
}
