package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/repositories"
	"elogika.vsb.cz/backend/services"
	services_course_item "elogika.vsb.cz/backend/services/courseItem"
	"elogika.vsb.cz/backend/services/inbus"
	services_test "elogika.vsb.cz/backend/services/test"
	"elogika.vsb.cz/backend/utils"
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
	initializers.LoadEnvVariables(nil)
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
		&models.EmailRecipient{},
		&models.EmailMessage{},
		&models.RecognizerFile{},
		&models.LogAccess{},
		&models.LogError{},

		&models.SupportTicket{},
		&models.SupportTicketComment{},
		&models.Announcement{},
		&models.AutoBonusAssignment{},
		&Migration{},
		&models.PushToken{},
		&models.TestInstanceRRWEB{},
		&models.Notification{},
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
	{
		Name: "20260116_null_time",
		Run: func(tx *gorm.DB) error {
			err := tx.Exec(`
				UPDATE test_instances
				SET started_at = NULL
				WHERE started_at <= '0001-12-30';
			`).Error
			if err != nil {
				return err
			}

			err = tx.Exec(`
				UPDATE test_instances
				SET ends_at = NULL
				WHERE ends_at <= '0001-12-30';
			`).Error
			if err != nil {
				return err
			}

			return tx.Exec(`
				UPDATE test_instances
				SET ended_at = NULL
				WHERE ended_at <= '0001-12-30';
			`).Error
		},
	},
	{
		Name: "20260117_copy_question_format_to_test",
		Run: func(tx *gorm.DB) error {
			var tests []models.Test
			if err := tx.
				Model(&models.Test{}).Unscoped().
				Preload("Questions").
				Preload("Questions.Question").
				Find(&tests).Error; err != nil {
				return errors.New("migration failed")
			}

			for _, test := range tests {
				for _, testQuestion := range test.Questions {
					testQuestion.QuestionFormat = testQuestion.Question.QuestionFormat
					if err := tx.Save(&testQuestion).Error; err != nil {
						return err
					}
				}
			}
			return nil
		},
	},
	{
		Name: "20260126_remove_sample_questiontype",
		Run: func(tx *gorm.DB) error {
			return tx.
				Model(&models.Question{}).Unscoped().
				Where("question_type = ?", "SAMPLE").
				Update("question_type", "PRACTISE").Error
		},
	},
	{
		Name: "20260127_set_result_target_time:2",
		Run: func(tx *gorm.DB) error {
			var results []*models.CourseItemResult

			if err := tx.
				Unscoped().
				Preload("TestInstance").
				Find(&results).Error; err != nil {
				return errors.New("migration failed")
			}

			for _, result := range results {
				if result.TestInstance != nil {
					if result.TestInstance.StartedAt == nil {
						result.TargetTime = result.CreatedAt
					} else {
						result.TargetTime = *result.TestInstance.StartedAt
					}
				}
				if result.ActivityInstance != nil {
					result.TargetTime = result.ActivityInstance.CreatedAt
				}

				err := tx.Save(&result).Error
				if err != nil {
					return err
				}
			}
			return nil
		},
	},
	{
		Name: "20260128_assign_question_points_1_assign_max_points",
		Run: func(tx *gorm.DB) error {
			var tests []models.Test
			if err := tx.
				Model(&models.Test{}).Unscoped().
				Preload("Questions").
				Preload("CourseItem").
				Find(&tests).Error; err != nil {
				return errors.New("migration failed")
			}

			testService := services_test.NewTestService(repositories.NewTestRepository(), services_course_item.NewCourseItemService(repositories.NewCourseItemRepository()))
			for _, test := range tests {
				testService.AssignMaxPointsPerQuestion(&test, test.CourseItem.PointsMax)

				for _, testQuestion := range test.Questions {
					if err := tx.Save(&testQuestion).Error; err != nil {
						return err
					}
				}
			}
			return nil
		},
	},
	{
		Name: "20260128_assign_question_points_2_create_column",
		Run: func(tx *gorm.DB) error {
			if err := tx.Exec(`ALTER TABLE course_item_results ADD old_points float;`).Error; err != nil {
				return err
			}

			return tx.Exec(`UPDATE course_item_results SET old_points = points;`).Error
		},
	},
	{
		Name: "20260128_assign_question_points_3_reevaluate_tests",
		Run: func(tx *gorm.DB) error {
			var testInstances []*models.TestInstance
			if err := tx.Unscoped().
				Preload("Questions", func(db *gorm.DB) *gorm.DB {
					return db.
						Joins("TestQuestion")
				}).
				Preload("Questions.Answers", func(db *gorm.DB) *gorm.DB {
					return db.
						Joins("TestQuestionAnswer").
						Joins("TestQuestionAnswer.Answer")
				}).
				Joins("Test").
				Joins("CourseItem").
				Joins("CourseItem.Parent").
				Joins("Result").
				Find(&testInstances).Error; err != nil {
				return errors.New("migration failed")
			}

			testService := services_test.NewTestService(repositories.NewTestRepository(), services_course_item.NewCourseItemService(repositories.NewCourseItemRepository()))
			for _, testInstance := range testInstances {
				_, _, err := testService.EvaluateInstance(tx, testInstance.ID, nil, true)
				if err != nil {
					return errors.New("failed")
				}
			}
			return nil
		},
	},
	{
		Name: "20260128_assign_question_points_4_compare_and_fix",
		Run: func(tx *gorm.DB) error {

			type TempResult struct {
				models.CourseItemResult
				OldPoints float64
			}

			var results []*TempResult
			if err := tx.
				Where("points != old_points").
				Find(&results).Error; err != nil {
				return errors.New("migration failed")
			}

			for _, result := range results {
				result.BonusPoints = utils.Round(result.OldPoints-result.Points, 2)
				message := "(System update  -> Rounding error fix)"
				if result.BonusPointsReason == "" {
					result.BonusPointsReason = message
				} else {
					result.BonusPointsReason = result.BonusPointsReason + "\n" + message
				}

				if err := tx.Save(&result).Error; err != nil {
					return err
				}
			}
			return nil
		},
	},
	{
		Name: "20260129_assign_courseitem_createdBy",
		Run: func(tx *gorm.DB) error {
			return tx.Model(&models.CourseItem{}).Where("1=1").Update("created_by_role", "GARANT").Error
		},
	},
	{
		Name: "20260131_test_recalculate everything",
		Run: func(tx *gorm.DB) error {
			return tx.Model(&models.CourseItemResult{}).Where("1=1").Update("selected", false).Error
		},
	},
	{
		Name: "20260131_test_recalculate_everything_2",
		Run: func(tx *gorm.DB) error {
			var courseUsers []*models.CourseUser
			if err := tx.Find(&courseUsers).Error; err != nil {
				return err
			}

			SCI := services_course_item.NewCourseItemService(repositories.NewCourseItemRepository())
			for _, v := range courseUsers {
				err := SCI.RepickAllResults(tx, v.CourseID, v.UserID)
				if err != nil {
					return errors.New("test")
				}
			}

			return nil
		},
	},
	{
		Name: "20260191_replace_user_notifications",
		Run: func(tx *gorm.DB) error {
			m, _ := json.Marshal(models.DefaultNotificationSettings)
			return tx.Model(&models.User{}).Where("1=1").Update("notification", string(m)).Error
		},
	},
	{
		Name: "20260409_force_notnull_migration",
		Run: func(tx *gorm.DB) error {
			return ForceMigrate(tx, &models.ActivityInstance{})
		},
	},
	{
		Name: "20260409_category_difficulties",
		Run: func(tx *gorm.DB) error {
			var categories []models.Category
			if err := tx.Preload("Steps").Find(&categories).Error; err != nil {
				return err
			}

			for _, c := range categories {
				difficulties := make(map[uint]uint)

				for _, s := range c.Steps {
					difficulties[s.Difficulty]++
				}

				maxDifficulty := uint(0)
				for diff, diff_count := range difficulties {
					maxDifficulty += diff + diff_count
				}

				c.MaxDifficulty = maxDifficulty
				if err := tx.Model(c).Update("max_difficulty", maxDifficulty).Error; err != nil {
					return err
				}
			}
			return nil
		},
	},
	{
		Name: "20260409_question_difficulties",
		Run: func(tx *gorm.DB) error {
			var questions []*models.CourseQuestion
			if err := tx.Preload("Steps").Preload("Category").Find(&questions).Error; err != nil {
				return err
			}

			for _, q := range questions {
				qs := services.NewQuestionService(repositories.NewQuestionRepository())
				err := qs.CalculateDifficulty(tx, q)
				if err != nil {
					return err
				}
			}
			return nil
		},
	},
	{
		Name: "20260905_fix_question_changedby_user",
		Run: func(tx *gorm.DB) error {
			var originalUser models.User
			tx.Where("Username = ?", "MAK0065").Find(&originalUser)

			var newUser models.User
			tx.Where("Username = ?", "MEN059").Find(&newUser)

			if err := tx.Model(models.Question{}).Where("created_by_id = ?", originalUser.ID).Update("created_by_id", newUser.ID).Error; err != nil {
				return err
			}
			return tx.Model(models.Question{}).Where("updated_by_id = ?", originalUser.ID).Update("updated_by_id", newUser.ID).Error
		},
	},
	{
		Name: "20261005_delete_notification_spam",
		Run: func(tx *gorm.DB) error {
			err := tx.Unscoped().Model(models.EmailRecipient{}).Where("id != 0").Delete(&models.EmailRecipient{}).Error
			if err != nil {
				return err
			}
			err = tx.Unscoped().Model(models.EmailMessage{}).Where("id != 0").Delete(&models.EmailMessage{}).Error
			if err != nil {
				return err
			}
			err = tx.Unscoped().Model(models.Notification{}).Where("id != 0").Delete(&models.Notification{}).Error
			if err != nil {
				return err
			}
			return nil
		},
	},
	{
		Name: "20261105_allow_empty_answers_courseitem_31_32_35_39",
		Run: func(tx *gorm.DB) error {
			var tests []models.Test
			if err := tx.
				Unscoped().
				Where("course_item_id IN ?", []uint{31, 32, 35, 39}).
				Find(&tests).Error; err != nil {
				return errors.New("migration failed")
			}

			for _, test := range tests {
				for i := range test.Blocks {
					test.Blocks[i].AllowEmptyAnswers = true
				}

				if err := tx.Save(&test).Error; err != nil {
					return err
				}
			}
			return nil
		},
	},
	{
		// Backfills CourseImportOptions.SubjectVersionID/SemesterID, which used to be resolved
		// from Code/Date on every import run. They are now resolved and stored on the course
		// itself whenever it is saved, so existing courses need a one-off backfill.
		Name: "20261117_backfill_course_import_ids",
		Run: func(tx *gorm.DB) error {
			var courses []*models.Course
			if err := tx.Unscoped().Find(&courses).Error; err != nil {
				return errors.New("migration failed")
			}

			client := inbus.InitInbusClient()
			for _, course := range courses {
				resolved, errResp := client.ResolveCourseImportOptions(course.ImportOptions)
				if errResp != nil {
					return fmt.Errorf("resolve import options for course %d: %s", course.ID, errResp.Message)
				}

				course.ImportOptions = resolved
				if err := tx.Save(course).Error; err != nil {
					return err
				}
			}
			return nil
		},
	},
	// {
	// 	// One question in the test on this course item was invalid (teacher's mistake).
	// 	// Voids that question for every test instance on the course item (clears its
	// 	// selected checkboxes, so nobody is scored on it, whether they'd originally
	// 	// gotten it right or wrong), adds back the bonus points it was worth, then
	// 	// re-evaluates each instance through the normal scoring path.
	// 	Name: "20261126_fix_invalid_question_courseitem_38",
	// 	Run: func(tx *gorm.DB) error {
	// 		const courseItemID = 38
	// 		const invalidQuestionID = 249 // id in the "questions" table, not test_questions.id
	// 		const bonusPoints = 1.67
	// 		const bonusReason = "chybná otázka"

	// 		var testInstanceIDs []uint
	// 		if err := tx.
	// 			Model(&models.TestInstance{}).
	// 			Where("course_item_id = ?", courseItemID).
	// 			Pluck("id", &testInstanceIDs).Error; err != nil {
	// 			return errors.New("migration failed: failed to load test instances")
	// 		}

	// 		testService := services_test.NewTestService(repositories.NewTestRepository(), services_course_item.NewCourseItemService(repositories.NewCourseItemRepository()))

	// 		for _, testInstanceID := range testInstanceIDs {
	// 			// Remove every selected answer for the invalid question in this instance
	// 			if err := tx.
	// 				Model(&models.TestInstanceQuestionAnswer{}).
	// 				Where("test_instance_question_id IN (?)", tx.
	// 					Model(&models.TestInstanceQuestion{}).
	// 					Select("test_instance_questions.id").
	// 					Joins("JOIN test_questions ON test_questions.id = test_instance_questions.test_question_id").
	// 					Where("test_instance_questions.test_instance_id = ? AND test_questions.question_id = ?", testInstanceID, invalidQuestionID),
	// 				).
	// 				Update("selected", false).Error; err != nil {
	// 				return err
	// 			}

	// 			// Add the bonus points and reason
	// 			var result models.CourseItemResult
	// 			if err := tx.
	// 				Where("test_instance_id = ?", testInstanceID).
	// 				First(&result).Error; err != nil {
	// 				return err
	// 			}

	// 			result.BonusPoints += bonusPoints
	// 			if result.BonusPointsReason == "" {
	// 				result.BonusPointsReason = bonusReason
	// 			} else {
	// 				result.BonusPointsReason = result.BonusPointsReason + "; " + bonusReason
	// 			}

	// 			if err := tx.Save(&result).Error; err != nil {
	// 				return err
	// 			}

	// 			// Re-evaluate through the normal scoring path, so Points/PointsTotal/Final
	// 			// reflect the cleared question and the new bonus consistently.
	// 			if _, _, err := testService.EvaluateInstance(tx, testInstanceID, nil, true); err != nil {
	// 				return errors.New("migration failed: evaluation error")
	// 			}
	// 		}

	// 		return nil
	// 	},
	// },
	// {
	// 	// Third and final pass over course item 38. The previous migration
	// 	// (20261126_fix_invalid_question_courseitem_38) handed the 1.67 bonus to every
	// 	// instance on the course item, but the teacher's mistake only reached the
	// 	// instances that actually had the broken answer set generated into them. This
	// 	// recomputes the bonus for every instance from scratch and OVERWRITES whatever
	// 	// the previous migration left behind (it sets the value, it does not add to it).
	// 	//
	// 	// Rules, in the order they are evaluated:
	// 	//  1. no checked answer anywhere in the instance                -> 0 points, no reason
	// 	//  2. at least one checked answer AND question 249 is among the
	// 	//     generated questions AND it was generated with one of the
	// 	//     broken answers                                            -> 1.67 points, "chybná otázka"
	// 	//  3. everything else                                           -> 0 points, no reason
	// 	//
	// 	// Every instance is logged with the inputs its decision was made from, so the run
	// 	// can be checked line by line against the rules above.
	// 	Name: "20261130_recompute_bonus_courseitem_38",
	// 	Run: func(tx *gorm.DB) error {
	// 		const logPrefix = "20261130_recompute_bonus_courseitem_38"

	// 		const courseItemID = 38
	// 		const invalidQuestionID = 249 // id in the "questions" table, not test_questions.id
	// 		const bonusPoints = 1.67
	// 		const bonusReason = "chybná otázka"

	// 		// ids in the "answers" table: the broken answer set of question 249.
	// 		// Question 249 is only faulty in the tests it was generated into with one of
	// 		// these; generated with any other answer set it is a perfectly valid question.
	// 		invalidAnswerIDs := []uint{11427, 11428, 11429, 11430, 11431, 11432, 11433, 11434}

	// 		var courseItem models.CourseItem
	// 		if err := tx.First(&courseItem, courseItemID).Error; err != nil {
	// 			return fmt.Errorf("%s: failed to load course item %d: %w", logPrefix, courseItemID, err)
	// 		}

	// 		var instances []*models.TestInstance
	// 		if err := tx.
	// 			Where("course_item_id = ?", courseItemID).
	// 			Order("id").
	// 			Find(&instances).Error; err != nil {
	// 			return fmt.Errorf("%s: failed to load test instances: %w", logPrefix, err)
	// 		}

	// 		courseItemService := services_course_item.NewCourseItemService(repositories.NewCourseItemRepository())

	// 		var empty, awarded, other, changed, missingResult int

	// 		log.Printf("%s: %d test instances on course item %d", logPrefix, len(instances), courseItemID)

	// 		for _, instance := range instances {
	// 			// Rule 1 input: did the student check anything at all in this instance?
	// 			var checkedAnswers int64
	// 			if err := tx.
	// 				Model(&models.TestInstanceQuestionAnswer{}).
	// 				Joins("JOIN test_instance_questions ON test_instance_questions.id = test_instance_question_answers.test_instance_question_id").
	// 				Where("test_instance_questions.test_instance_id = ?", instance.ID).
	// 				Where("test_instance_question_answers.selected = ?", true).
	// 				Count(&checkedAnswers).Error; err != nil {
	// 				return fmt.Errorf("%s: failed to count checked answers of instance %d: %w", logPrefix, instance.ID, err)
	// 			}

	// 			// Rule 2 input: was question 249 generated into this instance, and was it
	// 			// generated with one of the broken answers?
	// 			//
	// 			// This deliberately stops at test_question_answers instead of walking through
	// 			// test_instance_question_answers. Which answers were generated into the test is
	// 			// owned by test_question_answers.test_question_id, so joining on that FK is both
	// 			// what the rule says and immune to the known class of bug where an instance
	// 			// answer row points at another question's answer (course item 7's old incident).
	// 			// Also note answer_id exists on test_instance_question_answers as a dead legacy
	// 			// column, so it always has to be qualified.
	// 			var invalidAnswers int64
	// 			if err := tx.
	// 				Model(&models.TestInstanceQuestion{}).
	// 				Joins("JOIN test_questions ON test_questions.id = test_instance_questions.test_question_id").
	// 				Joins("JOIN test_question_answers ON test_question_answers.test_question_id = test_questions.id").
	// 				Where("test_instance_questions.test_instance_id = ?", instance.ID).
	// 				Where("test_questions.question_id = ?", invalidQuestionID).
	// 				Where("test_question_answers.answer_id IN ?", invalidAnswerIDs).
	// 				Count(&invalidAnswers).Error; err != nil {
	// 				return fmt.Errorf("%s: failed to count broken answers of instance %d: %w", logPrefix, instance.ID, err)
	// 			}

	// 			newBonusPoints := 0.0
	// 			newBonusReason := ""
	// 			rule := 0

	// 			switch {
	// 			case checkedAnswers == 0:
	// 				// Rule 1: nothing was ever filled in, so there is nothing to compensate.
	// 				rule = 1
	// 				empty++
	// 			case invalidAnswers > 0:
	// 				// Rule 2: the student sat a test that contained the broken question.
	// 				rule = 2
	// 				newBonusPoints = bonusPoints
	// 				newBonusReason = bonusReason
	// 				awarded++
	// 			default:
	// 				// Rule 3: a real attempt, but on a test the mistake never reached.
	// 				rule = 3
	// 				other++
	// 			}

	// 			var result models.CourseItemResult
	// 			err := tx.
	// 				Where("test_instance_id = ?", instance.ID).
	// 				First(&result).Error
	// 			if errors.Is(err, gorm.ErrRecordNotFound) {
	// 				log.Printf(
	// 					"%s: instance=%d student=%d checked=%d broken=%d rule=%d -> SKIPPED, no result row",
	// 					logPrefix, instance.ID, instance.ParticipantID, checkedAnswers, invalidAnswers, rule,
	// 				)
	// 				missingResult++
	// 				continue
	// 			}
	// 			if err != nil {
	// 				return fmt.Errorf("%s: failed to load result of instance %d: %w", logPrefix, instance.ID, err)
	// 			}

	// 			oldBonusPoints := result.BonusPoints
	// 			oldBonusReason := result.BonusPointsReason

	// 			// points_total is the field every result DTO actually displays, and it is
	// 			// normally kept in sync by EvaluateInstance (points + bonus). The previous
	// 			// migration left it holding the 1.67 for everyone, and RepickAllResults will
	// 			// not necessarily refresh it: it only recomputes points_total through
	// 			// SplitBonusPoints, which returns early for students who have no autobonus
	// 			// assignment. So it is written here, the same way EvaluateInstance writes it.
	// 			newPointsTotal := utils.Round(result.Points+newBonusPoints, 2)

	// 			if oldBonusPoints != newBonusPoints || oldBonusReason != newBonusReason || result.PointsTotal != newPointsTotal {
	// 				changed++
	// 			}

	// 			log.Printf(
	// 				"%s: instance=%d student=%d checked=%d broken=%d rule=%d -> bonus %.2f %q total %.2f (was bonus %.2f %q total %.2f)",
	// 				logPrefix, instance.ID, instance.ParticipantID, checkedAnswers, invalidAnswers, rule,
	// 				newBonusPoints, newBonusReason, newPointsTotal, oldBonusPoints, oldBonusReason, result.PointsTotal,
	// 			)

	// 			// A map is used on purpose: with a struct, GORM would skip the zero values
	// 			// that rules 1 and 3 need written (0 points and an empty reason).
	// 			if err := tx.
	// 				Model(&result).
	// 				Updates(map[string]any{
	// 					"bonus_points":        newBonusPoints,
	// 					"bonus_points_reason": newBonusReason,
	// 					"points_total":        newPointsTotal,
	// 				}).Error; err != nil {
	// 				return fmt.Errorf("%s: failed to update result %d: %w", logPrefix, result.ID, err)
	// 			}

	// 			// Same call the application makes after a test is finished or re-evaluated:
	// 			// it totals the points and picks the attempt that counts.
	// 			if errResp := courseItemService.RepickAllResults(tx, courseItem.CourseID, instance.ParticipantID); errResp != nil {
	// 				return fmt.Errorf(
	// 					"%s: failed to repick results of student %d: %s: %s",
	// 					logPrefix, instance.ParticipantID, errResp.Message, errResp.Details,
	// 				)
	// 			}
	// 		}

	// 		log.Printf(
	// 			"%s: done. instances=%d rule1_empty=%d rule2_bonus=%d rule3_none=%d changed=%d skipped_no_result=%d",
	// 			logPrefix, len(instances), empty, awarded, other, changed, missingResult,
	// 		)

	// 		return nil
	// 	},
	// },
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

func ForceMigrate(tx *gorm.DB, values ...interface{}) error {
	for _, value := range values {
		stmt := &gorm.Statement{DB: tx}
		if err := stmt.Parse(value); err != nil {
			return err
		}

		for _, field := range stmt.Schema.Fields {
			// Check if the field is an Identity/Auto-Increment column
			// MSSQL cannot handle AlterColumn on these.
			if field.AutoIncrement || field.DBName == "" {
				continue
			}

			err := tx.Migrator().AlterColumn(value, field.Name)
			if err != nil {
				return err
			}
		}
	}
	return nil
}
