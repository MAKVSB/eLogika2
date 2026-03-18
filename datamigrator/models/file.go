package models

import "time"

type File struct {
	CommonModel
	ID           uint      `gorm:"primaryKey"`
	UserID       uint      ``
	OriginalName string    ``
	StoredName   string    ``
	MIMEType     string    ``
	SizeBytes    int64     ``
	UploadedAt   time.Time ``
}

func (File) TableName() string {
	return "files"
}
