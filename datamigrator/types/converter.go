package types

import (
	"elogika.vsb.cz/migrator/models"
	"elogika.vsb.cz/migrator/models/enums"
	"gorm.io/gorm"
)

type DataConverterConfig struct {
	PREVIEW bool
	// Source
	OLD_COURSE_ID   int
	ROOT_CHAPTER_ID int // Since root chapter can be only one, pick which one it is (0 if pick first)
	// Destination
	MIGRATOR_USER_ID        uint
	NEW_ACADEMIC_YEAR_START uint
	NEW_SEMESTER            enums.SemesterEnum
	NEW_IMPORT_OPTIONS      models.CourseImportOptions
}

type DataConverter struct {
	Config  DataConverterConfig
	NewDBtx *gorm.DB
	OldDBtx *gorm.DB

	// Global memory
	NewCourseId uint

	// Mappers
	CourseTranslationMap   map[int]uint
	ChapterTranslationMap  map[int]uint
	CategoryTranslationMap map[int]uint
	StepTranslationMap     map[int]uint
	QuestionTranslationMap map[int]uint
	AnswerTranslationMap   map[int]uint
}
