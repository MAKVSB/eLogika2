package models

import (
	"database/sql"
	"time"

	"elogika.vsb.cz/backend/modules/common/enums"
)

// long standing tokens. (RefreshToken, ApiToken)
type AuthToken struct {
	TokenID    string                 `gorm:"primaryKey;size:36"`
	UserID     uint                   `gorm:"notnull"`
	IssuedAt   time.Time              `gorm:"notnull"`
	RevokedAt  sql.NullTime           ``
	RevokedFor enums.RevokedForEnum   `gorm:"notnull;size:6"`
	ExpiresAt  time.Time              `gorm:"notnull"`
	TokenType  enums.JWTTokenTypeEnum `gorm:"notnull;size:8"`
	Name       string                 `gorm:"notnull;size:50"`
}

func (AuthToken) TableName() string {
	return "tokens"
}
