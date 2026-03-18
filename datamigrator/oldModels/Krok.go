package oldmodels

import (
	"math"

	"elogika.vsb.cz/migrator/models"
	"elogika.vsb.cz/migrator/types"
)

type Krok struct {
	IDKrok    int     `gorm:"primarykey"`
	NazevKrok string  ``
	Obtiznost float64 ``
	Poradi    int     ``
	Smazany   bool    ``
}

func (Krok) TableName() string {
	return "krok"
}

func (k Krok) Convert(dc *types.DataConverter, categoryId uint) *models.Step {
	addStep := &models.Step{
		CategoryID: categoryId,
		Name:       k.NazevKrok,
		Difficulty: uint(math.Round(k.Obtiznost)),
	}

	if err := dc.NewDBtx.Save(&addStep).Error; err != nil {
		panic("Failed to save step: " + err.Error())
	}

	dc.StepTranslationMap[k.IDKrok] = addStep.ID

	return addStep
}
