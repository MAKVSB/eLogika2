package models

import (
	"encoding/json"
	"time"

	"elogika.vsb.cz/backend/modules/common/enums"
	"gorm.io/gorm"
)

type TestInstanceEvent struct {
	CommonModel
	ID        uint           `gorm:"primarykey"`
	CreatedAt time.Time      `gorm:"notnull"`
	DeletedAt gorm.DeletedAt ``

	TestInstanceID uint `gorm:"notnull"`
	UserID         uint `gorm:"notnull"`

	OccuredAt   time.Time                         `gorm:"notnull"`
	ReceivedAt  time.Time                         `gorm:"notnull"`
	EventSource enums.TestInstanceEventSourceEnum `gorm:"notnull;size:7"`
	EventType   enums.TestInstanceEventTypeEnum   `gorm:"notnull;size:20"`
	EventData   json.RawMessage                   `gorm:"notnull"`
	PageID      string                            `gorm:"notnull"`

	TestInstance *TestInstance ``
	User         *User         ``
}
