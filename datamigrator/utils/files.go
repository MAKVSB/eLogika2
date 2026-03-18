package utils

import (
	"errors"

	"elogika.vsb.cz/migrator/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func GenerateFileName(dbRef *gorm.DB, ext string) (string, error) {
	var newFileName string
	for i := 1; i > 0; i++ {
		candidate := uuid.New().String() + ext

		var file models.File
		if err := dbRef.Model(&models.File{}).
			Where("stored_name = ?", candidate).
			Limit(1).
			Find(&file).Error; err != nil {
			return "", errors.New("database error during UUID check")
		}

		if file.ID == 0 {
			newFileName = candidate
			break
		}

	}

	return newFileName, nil
}
