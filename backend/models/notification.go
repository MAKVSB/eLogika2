package models

import (
	"encoding/json"
	"fmt"
	"net/url"
	"reflect"
	"time"

	"elogika.vsb.cz/backend/modules/common/enums"
)

type Notification struct {
	ID        uint                        `gorm:"primaryKey"`
	UpdatedAt time.Time                   `gorm:"autoUpdateTime"`
	UserID    uint                        `gorm:"index;notnull"`
	Type      enums.NotificationEventEnum `gorm:"size:50;notnull"`
	Data      json.RawMessage             `gorm:"type:nvarchar(max);serializer:json"`

	CreatedAt time.Time
	ReadAt    *time.Time

	State enums.NotificationQueueStatusEnum `gorm:"default:PENDING;index"`
}

func CreateNotification[T any](recipientID uint, eventType enums.NotificationEventEnum, data T) (*Notification, error) {
	raw, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}

	return &Notification{
		UserID: recipientID,
		Type:   eventType,
		Data:   raw,
		State:  enums.NotificationQueueStatusPending,
	}, nil
}

func EncodeUrl(typ enums.NotificationEventEnum, ndata any) string {
	params := url.Values{}
	params.Add("Type", typ.TSName())

	v := reflect.ValueOf(ndata)

	// If it's a pointer, get the underlying element
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}

	// We can only range over Structs
	if v.Kind() == reflect.Struct {
		t := v.Type()
		for i := 0; i < v.NumField(); i++ {
			field := t.Field(i)
			value := v.Field(i)

			// Use the JSON tag as the key if available, otherwise use field name
			key := field.Tag.Get("json")
			if key == "" || key == "-" {
				key = field.Name
			}

			params.Add(key, fmt.Sprintf("%v", value.Interface()))
		}
	}

	return params.Encode()
}

func (n Notification) GetNotificationData() (uint, enums.NotificationEventI, error) {
	switch n.Type {
	case enums.NotificationEventGradeChanged:
		var data enums.NotificationEventGradeChangedData
		err := json.Unmarshal(n.Data, &data)
		data.Url = EncodeUrl(n.Type, data)
		return data.CourseID, data, err
	case enums.NotificationEventRecognizerReport:
		var data enums.NotificationEventRecognizerReportData
		err := json.Unmarshal(n.Data, &data)
		data.Url = EncodeUrl(n.Type, data)
		return data.CourseID, data, err
	default:
		panic(fmt.Sprintf("unexpected enums.NotificationEventEnum: %#v", n.Type))
	}
}
