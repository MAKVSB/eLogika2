package models

import "time"

// LogAccess představuje záznam v logovací tabulce.
type PushToken struct {
	ID        uint      `gorm:"primaryKey;autoIncrement"`
	CreatedAt time.Time ``
	UserID    uint      `` // Request UUID ,null if failed system call (cron)
	Token     string    `gorm:"index"`
}
