package models

import (
	"time"

	"elogika.vsb.cz/backend/modules/common/enums"
	"gorm.io/gorm"
)

var DefaultNotificationSettings = NotificationSettings{
	Discord:   enums.NotificationEventEnumAll,
	DiscordID: "",
	Email:     enums.NotificationEventEnumAll,
	Push:      enums.NotificationEventEnumAll,
}

type NotificationSettings struct {
	Discord   []enums.NotificationEventEnum `json:"discord" binding:"required"`
	DiscordID string                        `json:"discordId"`
	Email     []enums.NotificationEventEnum `json:"email" binding:"required"`
	Push      []enums.NotificationEventEnum `json:"push" binding:"required"`
}

type User struct {
	CommonModel
	ID        uint           `gorm:"primarykey"`
	CreatedAt time.Time      `gorm:"notnull"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime;notnull"`
	DeletedAt gorm.DeletedAt ``
	Version   uint           `gorm:"notnull"`

	DegreeBefore       string                     `gorm:"size:20;default:"`         // Degree before name
	FirstName          string                     `gorm:"notnull;size:50;default:"` // First name of the user
	FamilyName         string                     `gorm:"notnull;size:50"`          // Family name of the user
	DegreeAfter        string                     `gorm:"size:20"`                  // Degree after name
	Username           string                     `gorm:"notnull:size:120"`         // Username
	Password           string                     `gorm:"notnull;size:100"`         // Hashed password
	Email              string                     `gorm:"notnull;size:100"`         // Email of the user
	Notification       NotificationSettings       `gorm:"serializer:json"`          // Notification setting
	Type               enums.UserTypeEnum         `gorm:"default:NORMAL"`           // System-wide user permissions
	IdentityProvider   enums.IdentityProviderEnum `gorm:"notnull;size:4"`           // Provider to link user data with
	IdentityProviderID string                     `gorm:"size:40"`                  // Data to link provider entity

	PushTokens  []*PushToken  ``
	UserCourses []*CourseUser ``

	// Temp helper data
	Results             []*CourseItemResult  `gorm:"foreignKey:StudentID"`
	ApiTokens           []*AuthToken         `gorm:"foreignKey:UserID"`
	AutoBonusAssignment *AutoBonusAssignment `gorm:"foreignKey:StudentID"`
}

func (user User) FullName() string {
	tmpDegreeBefore := ""
	if user.DegreeBefore != "" {
		tmpDegreeBefore = user.DegreeBefore + " "
	}
	tmpDegreeAfter := ""
	if user.DegreeBefore != "" {
		tmpDegreeAfter = ", " + user.DegreeAfter
	}

	return tmpDegreeBefore + user.FirstName + " " + user.FamilyName + tmpDegreeAfter
}

func (User) TableName() string {
	return "users"
}
