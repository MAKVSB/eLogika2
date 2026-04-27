package models

import "time"

type File struct {
	CommonModel
	ID           uint      `gorm:"primaryKey"`
	UserID       uint      `gorm:"notnull"`
	OriginalName string    `gorm:"notnull"`
	StoredName   string    `gorm:"notnull;size:40"`
	MIMEType     string    `gorm:"notnull;size:255"`
	SizeBytes    int64     `gorm:"notnull"`
	UploadedAt   time.Time `gorm:"notnull"`
}

func (File) TableName() string {
	return "files"
}
