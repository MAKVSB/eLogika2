package models

import (
	"encoding/json"
)

type TestInstanceRRWEB struct {
	CommonModel
	TestInstanceID uint `json:"-"`
	UserID         uint `json:"-"`

	Type      int             `json:"type"`
	Data      json.RawMessage `json:"data"`
	Timestamp int64           `json:"timestamp"`
	PageToken string          `json:"pageToken"`
}
