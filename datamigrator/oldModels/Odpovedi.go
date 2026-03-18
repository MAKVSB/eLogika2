package oldmodels

import (
	"elogika.vsb.cz/migrator/models"
	"elogika.vsb.cz/migrator/types"
	"elogika.vsb.cz/migrator/utils"
)

type Odpovedi struct {
	IDOdpoved      int    `gorm:"primarykey"`
	Spravna        bool   ``
	TextOdpovedi   string ``
	Vysvetleni     string ``
	PredpCasReseni int    ``
	Smazana        bool   ``

	// Dodáno
	TextOdpovediTiptap *models.TipTapContent `gorm:"-"`
}

func (Odpovedi) TableName() string {
	return "odpovedi"
}

func (o Odpovedi) Convert(dc *types.DataConverter, IDOtazka int) *models.Answer {
	// Preprocess
	var questionImages []*ObrazekOtazkaOdpoved
	if err := dc.OldDBtx.
		Model(&ObrazekOtazkaOdpoved{}).
		Where("id_otazka = ?", IDOtazka).
		Where("id_odpoved = ?", o.IDOdpoved).
		Find(&questionImages).Error; err != nil {
		panic("Failed to find question files: " + err.Error())
	}

	if len(questionImages) != 0 {
		panic("files found, during implementation of this migrator question files were not required to migrate")
	}

	answerContent := utils.ConvertToTiptap(o.TextOdpovedi)
	answerExplanationContent := utils.ConvertToTiptap(o.Vysvetleni)

	addAnswer := &models.Answer{
		Version: 1,
		Content: answerContent,
		// ContentFiles:     []*models.File{}, // Not required since no files were in migrated dataset
		Explanation: answerExplanationContent,
		TimeToSolve: o.PredpCasReseni,
		Correct:     o.Spravna,
	}

	if err := dc.NewDBtx.Save(&addAnswer).Error; err != nil {
		panic("Failed to save answer: " + err.Error())
	}

	return addAnswer
}
