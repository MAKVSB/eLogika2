package oldmodels

import (
	"elogika.vsb.cz/migrator/models"
	"elogika.vsb.cz/migrator/types"
)

type Kategorie struct {
	IDKategorie    int     `gorm:"primarykey"`
	NazevKategorie string  ``
	Popis          string  ``
	Rovnice        string  ``
	Hodnota        float64 ``
	Smazana        bool    ``
	IDRole         int     ``
	IDUzivatel     int     ``

	Kroky  []Krok   `gorm:"many2many:kategorie_krok;foreignKey:IDKategorie;joinForeignKey:IDKategorie;References:IDKrok;joinReferences:IDKrok"`
	Otazky []Otazky `gorm:"foreignKey:IDKategorie"`
}

func (Kategorie) TableName() string {
	return "kategorie"
}

func (k Kategorie) Convert(dc *types.DataConverter, newChapterId uint) *models.Category {
	addCategory := &models.Category{
		Version:   1,
		CourseID:  dc.NewCourseId,
		ChapterID: newChapterId,
		Name:      k.NazevKategorie,
	}

	if err := dc.NewDBtx.Save(&addCategory).Error; err != nil {
		panic("Failed to save category: " + err.Error())
	}

	dc.CategoryTranslationMap[k.IDKategorie] = addCategory.ID

	for _, kk := range k.Kroky {
		kk.Convert(dc, addCategory.ID)
	}

	for _, ko := range k.Otazky {
		ko.Convert(dc, newChapterId, addCategory.ID)
	}

	return addCategory
}
