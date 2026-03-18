package oldmodels

import (
	"time"
)

type Notes struct {
	IDNotes      int       `gorm:"primarykey"`
	Name         string    ``
	Text         string    ``
	id_user      int       ``
	DateInserted time.Time ``
	Deleted      bool      ``
}

func (Notes) TableName() string {
	return "Notes"
}
