package oldmodels

import (
	"elogika.vsb.cz/migrator/models"
	"elogika.vsb.cz/migrator/types"
)

type Kapitoly struct {
	IDKapitola int    `gorm:"primarykey"`
	Nazev      string ``
	ParentID   *int   ``
	Smazana    bool   ``

	Kategorie []Kategorie `gorm:"many2many:kapitola_kategorie;foreignKey:IDKapitola;joinForeignKey:IDKapitola;References:IDKategorie;joinReferences:IDKategorie"`
	Materialy []Material  `gorm:"foreignkey:IDKapitola"`
}

func (Kapitoly) TableName() string {
	return "kapitoly"
}

func (k Kapitoly) Convert(dc *types.DataConverter, isNewRoot bool) *models.Chapter {
	tiptapContent, files := k.prepareContent(dc)

	var newParentId *uint
	// Calculate parent
	if k.ParentID == nil {
		// Is root. I need to pick only one
		if isNewRoot {
			newParentId = nil
			dc.Config.ROOT_CHAPTER_ID = k.IDKapitola
		} else {
			pid, ok := dc.ChapterTranslationMap[dc.Config.ROOT_CHAPTER_ID]
			if !ok {
				panic("not_ok error")
			}
			newParentId = &pid
		}
	} else {
		pid, ok := dc.ChapterTranslationMap[*k.ParentID]
		if !ok {
			panic("not_ok error")
		}
		newParentId = &pid
	}

	// Count order
	addChapter := &models.Chapter{
		Version:      1,
		CourseID:     dc.NewCourseId,
		Name:         k.Nazev,
		ParentID:     newParentId,
		Content:      tiptapContent,
		Visible:      false,
		Order:        k.getOrder(dc, newParentId),
		ContentFiles: files, // Assign later
	}

	if err := dc.NewDBtx.Save(&addChapter).Error; err != nil {
		panic("Failed to save chapter: " + err.Error())
	}

	dc.ChapterTranslationMap[k.IDKapitola] = addChapter.ID

	for _, kk := range k.Kategorie {
		kk.Convert(dc, addChapter.ID)
	}

	return addChapter
}

func (k Kapitoly) getOrder(dc *types.DataConverter, newParentId *uint) uint {
	var order int64
	query := dc.NewDBtx.Model(&models.Chapter{}).
		Where("course_id = ?", dc.NewCourseId)

	if newParentId == nil {
		query = query.Where("parent_id IS NULL")
	} else {
		query = query.Where("parent_id = ?", newParentId)
	}

	if err := query.
		Count(&order).Error; err != nil {
		panic("Failed to calculate ordering: " + err.Error())
	}
	return uint(order) + 1
}

func (k Kapitoly) prepareContent(dc *types.DataConverter) (*models.TipTapContent, []*models.File) {
	var oldStudySupport []Material
	if err := dc.OldDBtx.
		Model(Material{}).
		Where("id_kapitola = ?", k.IDKapitola).
		Find(&oldStudySupport).Error; err != nil {
		panic("Failed to load study materials from old db: " + err.Error())
	}

	chapterTiptapContent := []*models.TipTapContent{}
	chapterFiles := []*models.File{}

	for _, oss := range oldStudySupport {
		file, fileTiptap := oss.Convert(dc)
		chapterTiptapContent = append(chapterTiptapContent, fileTiptap)
		chapterFiles = append(chapterFiles, file)
	}

	return &models.TipTapContent{
		Type:    "doc",
		Content: chapterTiptapContent,
	}, chapterFiles
}
