package oldmodels

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"elogika.vsb.cz/migrator/models"
	"elogika.vsb.cz/migrator/types"
	"elogika.vsb.cz/migrator/utils"
)

type ObrazekOtazkaOdpoved struct {
	IDObrazekOtOd     int    `gorm:"primarykey"`
	IDOtazka          int    ``
	IDOdpoved         *int   ``
	Soubor            []byte `json:"-"`
	SouborNazev       string ``
	SouborContentType string ``
}

func (ObrazekOtazkaOdpoved) TableName() string {
	return "obrazek_otazka_odpoved"
}

func (m ObrazekOtazkaOdpoved) Convert(dc *types.DataConverter) (*models.File, *models.TipTapContent) {
	ext := strings.ToLower(filepath.Ext(m.SouborNazev))
	if ext == "" || len(ext) > 10 {
		panic("failed to parse file extension")
	}

	newFileName, err := utils.GenerateFileName(dc.NewDBtx, ext)
	if err != nil {
		panic("Failed to generate new random name")
	}

	// Write bytes to file
	if err := os.MkdirAll("uploads/", 0755); err != nil {
		panic("Failed to create uploads folder")
	}

	if err := os.WriteFile("uploads/"+newFileName, m.Soubor, 0777); err != nil {
		panic("Failed to write file: " + err.Error())
	}

	mimeType := http.DetectContentType(m.Soubor)

	file := &models.File{
		UserID:       dc.Config.MIGRATOR_USER_ID,
		OriginalName: m.SouborNazev,
		StoredName:   newFileName,
		MIMEType:     mimeType,
		SizeBytes:    int64(len(m.Soubor)),
		UploadedAt:   time.Now(),
	}

	if err := dc.NewDBtx.Save(&file).Error; err != nil {
		panic("Failed to save file")
	}

	tiptapContent := &models.TipTapContent{
		Type: "custom-image",
		Attrs: map[string]interface{}{
			"id":               file.ID,
			"mode":             "storage",
			"originalFilename": file.OriginalName,
			"src":              file.StoredName,
			"type":             file.MIMEType,
			"width":            0,
		},
	}

	return file, tiptapContent
}
