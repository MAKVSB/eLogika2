package main

import (
	"errors"

	"elogika.vsb.cz/migrator/initializers"
	models "elogika.vsb.cz/migrator/models"
	"elogika.vsb.cz/migrator/models/enums"
	oldmodels "elogika.vsb.cz/migrator/oldModels"
	"elogika.vsb.cz/migrator/types"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func init() {
	initializers.SetupConstants()
	initializers.ConnectToDB()
}

func main() {
	// Configuration
	migrator := &types.DataConverter{
		Config: types.DataConverterConfig{
			// Source
			OLD_COURSE_ID: 192,
			// Destination
			MIGRATOR_USER_ID:        1,
			NEW_ACADEMIC_YEAR_START: 2026,
			NEW_SEMESTER:            enums.SemesterWinter,
			NEW_IMPORT_OPTIONS: models.CourseImportOptions{
				Date: "", // TODO
				Code: "", // TODO
			},
		},
		OldDBtx: initializers.OldDB,
		NewDBtx: nil,

		//Initialize empty translation maps
		CourseTranslationMap:   make(map[int]uint),
		ChapterTranslationMap:  make(map[int]uint),
		CategoryTranslationMap: make(map[int]uint),
		StepTranslationMap:     make(map[int]uint),
		QuestionTranslationMap: make(map[int]uint),
		AnswerTranslationMap:   make(map[int]uint),
	}

	oldData := LoadOldStructureData(migrator.Config.OLD_COURSE_ID)

	initializers.NewDB.Transaction(func(tx *gorm.DB) error {
		migrator.NewDBtx = tx

		oldData.Convert(migrator)

		return nil
	})
}

func LoadOldStructureData(oldId int) oldmodels.KurzInfo {
	var result oldmodels.KurzInfo
	if err := initializers.OldDB.
		Where("id_kurz_info", oldId).
		Preload("Kurz").
		// Preload("Kapitoly", initializers.OldDB.Where("smazana = ?", false).Order("parent_id ASC")).
		// Preload("Kapitoly.Kategorie", initializers.OldDB.Where("smazana = ?", false)).
		// Preload("Kapitoly.Kategorie.Kroky", initializers.OldDB.Where("smazany = ?", false)).
		// Preload("Kapitoly.Kategorie.Otazky", initializers.OldDB.Where("smazana = ?", false)).
		// Preload("Kapitoly.Kategorie.Otazky.Kroky", initializers.OldDB.Where("smazany = ?", false)).
		// Preload("Kapitoly.Kategorie.Otazky.Odpovedi", initializers.OldDB.Where("smazana = ?", false)).
		// Preload("Limity", initializers.OldDB.Where("smazana = ?", false)).
		// Preload("Semestr", initializers.OldDB.Where("smazany = ?", false)).
		Preload("Kapitoly").
		Preload("Kapitoly.Kategorie").
		Preload("Kapitoly.Kategorie.Kroky").
		Preload("Kapitoly.Kategorie.Otazky").
		Preload("Kapitoly.Kategorie.Otazky.Kroky").
		Preload("Kapitoly.Kategorie.Otazky.Odpovedi").
		Preload("Limity").
		Preload("Semestr").
		Find(&result).Error; err != nil {
		panic(err.Error())
	}
	return result
}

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
