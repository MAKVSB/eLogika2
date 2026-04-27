package models

type TestInstanceRRWEB struct {
	CommonModel
	TestInstanceID uint `json:"-"`
	UserID         uint `json:"-"`

	Data      []byte `json:"data"`
	PageToken string `json:"pageToken"`
}
