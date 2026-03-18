package oldmodels

import (
	"elogika.vsb.cz/migrator/initializers"
	"elogika.vsb.cz/migrator/models"
	"elogika.vsb.cz/migrator/types"
)

type KurzInfo struct {
	IDKurzInfo   int  `gorm:"primarykey"`
	IDKurz       int  ``
	IDNezarazeno int  ``
	Smazany      bool ``

	Kurz     *Kurz        `gorm:"foreignKey:IDKurz;references:IDKurz"`
	Kapitoly []Kapitoly   `gorm:"many2many:kurz_kapitola;foreignKey:IDKurzInfo;joinForeignKey:IDKurzInfo;References:IDKapitola;joinReferences:IDKapitola"`
	Limity   []KurzLimits `gorm:"many2many:kurz_limits;foreignKey:IDKurzInfo;joinForeignKey:IDKurzInfo;References:IDKurzInfo;joinReferences:IDKurzInfo"`

	Semestr []Semestr `gorm:"many2many:semestr_kurz;foreignKey:IDKurzInfo;joinForeignKey:IDKurzInfo;References:IDSemestr;joinReferences:IDSemestr"`
	Sablony []Sablona `gorm:"foreignkey:IDKurzInfo"`
}

func (KurzInfo) TableName() string {
	return "kurz_info"
}

func (ki KurzInfo) Convert(dc *types.DataConverter) {
	course := ki.CreateCourse(dc)
	rootChapter := ki.CreateRootChapter(dc)

	// Assign chapter to course as root
	course.ChapterID = &rootChapter.ID
	if err := dc.NewDBtx.Save(&course).Error; err != nil {
		panic("Failed to set root chapter: " + err.Error())
	}

	ki.CreateChapters(dc)
}

func (ki KurzInfo) CreateCourse(dc *types.DataConverter) *models.Course {
	newCourse := &models.Course{
		Version:   1,
		Name:      ki.Kurz.Nazev,
		Content:   initializers.DefaultTipTapContent,
		Shortname: ki.Kurz.Zkratka,
		Public:    false,
		Year:      dc.Config.NEW_ACADEMIC_YEAR_START,
		Semester:  dc.Config.NEW_SEMESTER,
		// ChapterID:      new(uint), // Will be appended later
		PointsMin:      51,
		PointsMax:      100,
		ImportOptions:  dc.Config.NEW_IMPORT_OPTIONS,
		AutoBonusOrder: []uint{},
	}

	if err := dc.NewDBtx.Save(&newCourse).Error; err != nil {
		panic("Failed to create course: " + err.Error())
	}
	dc.CourseTranslationMap[ki.IDKurzInfo] = newCourse.ID
	dc.NewCourseId = newCourse.ID
	return newCourse
}

func (ki KurzInfo) CreateRootChapter(dc *types.DataConverter) *models.Chapter {
	for _, oldChapter := range ki.Kapitoly {
		if oldChapter.IDKapitola == ki.IDNezarazeno {
			return oldChapter.Convert(dc, true)
		}
	}
	panic("Root chapter id specified, but not found")
}

func (ki KurzInfo) CreateChapters(dc *types.DataConverter) {
	for _, oldChapter := range ki.Kapitoly {
		if oldChapter.IDKapitola == dc.Config.ROOT_CHAPTER_ID {
			// Skip cause root chapter is already created
			continue
		}
		oldChapter.Convert(dc, false)
	}
}
