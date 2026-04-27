package oldmodels

import (
	"time"

	"elogika.vsb.cz/migrator/models"
	"elogika.vsb.cz/migrator/models/enums"
	"elogika.vsb.cz/migrator/types"
	"elogika.vsb.cz/migrator/utils"
)

type Otazky struct {
	IDOtazka           int        `gorm:"primarykey"`
	Zadani             string     ``
	IDZarazeni         int        ``
	PredpCasPrecteni   int        ``
	Smazana            bool       ``
	IDKategorie        int        ``
	IDRole             int        ``
	DatumEvidence      time.Time  ``
	IDUzivatelKontrola *int       ``
	DatumKontrola      *time.Time ``
	Prekontrolovano    bool       ``

	// Dodáno
	Odpovedi  []*Odpovedi `gorm:"many2many:otazka_odpoved;foreignKey:IDOtazka;joinForeignKey:IDOtazka;References:IDOdpoved;joinReferences:IDOdpoved"`
	Uzivatele []*Uzivatel `gorm:"many2many:otazka_uzivatel;foreignKey:IDOtazka;joinForeignKey:IDOtazka;References:IDUzivatel;joinReferences:IDUzivatel"`
	Kroky     []*Krok     `gorm:"many2many:krok_otazka;foreignKey:IDOtazka;joinForeignKey:IDOtazka;References:IDKrok;joinReferences:IDKrok"`
}

func (Otazky) TableName() string {
	return "otazky"
}

func (o Otazky) Convert(dc *types.DataConverter, newChapterId uint, newCategoryId uint) *models.Category {
	// Preprocess
	var questionImages []*ObrazekOtazkaOdpoved
	if err := dc.OldDBtx.
		Model(&ObrazekOtazkaOdpoved{}).
		Where("id_otazka = ?", o.IDOtazka).
		Where("id_odpoved is NULL").
		Find(&questionImages).Error; err != nil {
		panic("Failed to find question files: " + err.Error())
	}

	if len(questionImages) != 0 {
		panic("files found, during implementation of this migrator question files were not required to migrate")
	}

	questionContent := utils.ConvertToTiptap(o.Zadani)

	questionFormat := enums.QuestionFormatOpen
	if len(o.Odpovedi) == 0 {
		panic("nemá odpovědi ?")
	} else if len(o.Odpovedi) == 1 {
		questionFormat = enums.QuestionFormatOpen
	} else {
		questionFormat = enums.QuestionFormatTest
	}

	questionType := enums.QuestionTypeExam
	if o.IDZarazeni == 1 {
		questionType = enums.QuestionTypeExam
	} else {
		questionType = enums.QuestionTypePractise
	}

	addQuestion := &models.Question{
		CreatedAt:   o.DatumEvidence,
		CreatedByID: dc.Config.MIGRATOR_USER_ID,
		UpdatedAt:   time.Now(),
		UpdatedByID: dc.Config.MIGRATOR_USER_ID,
		Version:     1,
		QuestionGroup: &models.QuestionGroup{
			CreatedAt:    o.DatumEvidence,
			UpdatedAt:    time.Now(),
			OriginalName: truncateString(o.Zadani, 100),
		},
		Title:   truncateString(o.Zadani, 100),
		Content: questionContent,
		// ContentFiles:       []*models.File{}, // Not required since no files were in migrated dataset
		TimeToRead:         o.PredpCasPrecteni,
		QuestionType:       questionType,
		QuestionFormat:     questionFormat,
		IncludeAnswerSpace: true,
		ManagedBy:          enums.CourseUserRoleGarant,
		Active:             false,
	}

	if err := dc.NewDBtx.Save(&addQuestion).Error; err != nil {
		panic("Failed to save question: " + err.Error())
	}

	// Answers
	count := 0
	for _, oo := range o.Odpovedi {
		if oo.TextOdpovedi != "" {
			answer := oo.Convert(dc, o.IDOtazka)
			questionAnswer := &models.QuestionAnswer{
				Version:    1,
				QuestionID: addQuestion.ID,
				AnswerID:   answer.ID,
			}

			if err := dc.NewDBtx.Save(&questionAnswer).Error; err != nil {
				panic("Failed to save question answer link: " + err.Error())
			}
			count++
		}
	}

	addQuestion.AnswerCount = uint(count)
	if err := dc.NewDBtx.Save(&addQuestion).Error; err != nil {
		panic("Failed to save question: " + err.Error())
	}

	//Steps
	var idKroku []uint
	for _, ok := range o.Kroky {
		idKroku = append(idKroku, dc.StepTranslationMap[ok.IDKrok])
	}
	var steps []*models.Step
	if len(idKroku) != 0 {
		if err := dc.NewDBtx.
			Where("id in ?", steps).
			Find(&steps).Error; err != nil {
			panic("Failed to load steps for question: " + err.Error())
		}
	}

	addCourseQuestion := &models.CourseQuestion{
		Version:    1,
		CourseID:   dc.NewCourseId,
		QuestionID: addQuestion.ID,
		ChapterID:  newChapterId,
		CategoryID: &newCategoryId,
		Steps:      steps,
	}

	if err := dc.NewDBtx.Save(&addCourseQuestion).Error; err != nil {
		panic("Failed to save question link: " + err.Error())
	}

	dc.QuestionTranslationMap[o.IDOtazka] = addQuestion.QuestionGroupID

	return nil
}

func truncateString(s string, maxLen int) string {
	runes := []rune(s) // Převedení na znaky
	if len(runes) <= maxLen {
		return s
	}
	return string(runes[:maxLen])
}
