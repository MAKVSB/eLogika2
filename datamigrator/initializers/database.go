package initializers

import (
	"log"
	"os"
	"time"

	"elogika.vsb.cz/migrator/models"
	"gorm.io/driver/sqlserver"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var OldDB *gorm.DB
var NewDB *gorm.DB

func ConnectToDB() {
	var err error
	gormLogger := logger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags),
		logger.Config{
			LogLevel:      logger.Info,
			SlowThreshold: time.Second,
		},
	)

	NewDB, err = gorm.Open(sqlserver.Open("sqlserver://sa:Str0ng!Passw0rd@127.0.0.1:1433?database=elogika2025"), &gorm.Config{
		SkipDefaultTransaction: true,
		Logger:                 gormLogger,
	})
	if err != nil {
		log.Fatal("Failed to connect to database server")
	}

	OldDB, err = gorm.Open(sqlserver.Open("sqlserver://elogika2025:Str0ng!Passw0rd@elogika.vsb.cz:1433?database=elogika_ostra"), &gorm.Config{
		SkipDefaultTransaction: true,
		Logger:                 gormLogger,
	})
	if err != nil {
		log.Fatal("Failed to connect to database server")
	}
}

var DefaultTipTapContent *models.TipTapContent

func SetupConstants() {
	DefaultTipTapContent = &models.TipTapContent{
		Type: "doc",
		Content: []*models.TipTapContent{
			{
				Type:    "paragraph",
				Content: []*models.TipTapContent{},
			},
		},
	}
}
