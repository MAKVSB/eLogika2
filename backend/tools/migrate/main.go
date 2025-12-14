package main

import (
	"fmt"
	"time"

	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	"gorm.io/gorm"
)

type MigrationFn struct {
	Name string
	Run  func(tx *gorm.DB) error
}

type Migration struct {
	ID            uint      `gorm:"primaryKey"`
	MigrationName string    `gorm:"not null"`
	RanAt         time.Time `gorm:"not null"`
}

func init() {
	initializers.LoadEnvVariables()
	initializers.ConnectToDB(true)
}

func main() {
	err := initializers.DB.AutoMigrate(
		&models.Question{},
		&models.Answer{},
		&models.QuestionCheck{},
		&models.CourseQuestion{},
		&models.QuestionAnswer{},
		&models.User{},
		&models.Course{},
		&models.CourseUser{},
		&models.AuthToken{},
		&models.File{},
		&models.Step{},
		&models.Chapter{},
		&models.Category{},

		&models.CourseItemGroup{},
		&models.CourseItemActivity{},
		&models.CourseItemTest{},
		&models.CourseItem{},

		&models.TemplateBlockSegment{},
		&models.TemplateBlock{},
		&models.Template{},
		&models.Term{},
		&models.UserTerm{},

		&models.Test{},
		&models.TestQuestion{},
		&models.TestQuestionAnswer{},

		&models.TestInstance{},
		&models.TestInstanceQuestion{},
		&models.TestInstanceQuestionAnswer{},

		&models.CourseItemResult{},
		&models.Class{},
		&models.ClassStudent{},
		&models.ClassTutor{},
		&models.TestInstanceEvent{},
		&models.ActivityInstance{},
		&models.Email{},
		&models.RecognizerFile{},
		&models.LogAccess{},
		&models.LogError{},

		&models.SupportTicket{},
		&models.SupportTicketComment{},
		&models.Announcement{},
		&models.AutoBonusAssignment{},
		&Migration{},
	)

	if err != nil {
		panic(err)
	}

	err = RunMigrations(initializers.DB)
	if err != nil {
		panic(err)
	}
}

var migrations = []MigrationFn{
	{
		Name: "20251213_copy_points",
		Run: func(tx *gorm.DB) error {
			return tx.Exec(`
			    UPDATE course_item_results
			    SET points_total = points
			`).Error
		},
	},
}

func RunMigrations(db *gorm.DB) error {
	for _, m := range migrations {
		var count int64
		db.Model(&Migration{}).
			Where("migration_name = ?", m.Name).
			Count(&count)

		if count > 0 {
			continue // already ran
		}

		err := db.Transaction(func(tx *gorm.DB) error {
			if err := m.Run(tx); err != nil {
				return err
			}

			return tx.Create(&Migration{
				MigrationName: m.Name,
				RanAt:         time.Now(),
			}).Error
		})

		if err != nil {
			return fmt.Errorf("migration %s failed: %w", m.Name, err)
		}
	}

	return nil
}
