package services_autobonus

import (
	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/repositories"
	"elogika.vsb.cz/backend/utils"
	"gorm.io/gorm"
)

type AutobonusService struct {
	autobonusRepo *repositories.AutobonusRepository
}

func NewAutobonusService(repo *repositories.AutobonusRepository) *AutobonusService {
	return &AutobonusService{autobonusRepo: repo}
}

func (r *AutobonusService) SplitBonusPointsAllStudents(
	dbRef *gorm.DB,
	courseID uint,
) *common.ErrorResponse {
	var courseUsersIDs []uint
	if err := dbRef.
		Model(&models.CourseUser{}).
		Where("course_id = ?", courseID).
		Pluck("user_id", &courseUsersIDs).Error; err != nil {
		return &common.ErrorResponse{
			Code:    404,
			Message: "Failed to fetch course",
			Details: err.Error(),
		}
	}

	for _, courseUserID := range courseUsersIDs {
		r.SplitBonusPoints(dbRef, courseID, courseUserID)
	}

	return nil
}

func (r *AutobonusService) SplitBonusPoints(
	dbRef *gorm.DB,
	courseID uint,
	studentID uint,
) *common.ErrorResponse {
	bonusPointAssignment, err := r.autobonusRepo.GetAutobonusForStudent(dbRef, courseID, studentID)
	if err != nil {
		return err
	}

	if bonusPointAssignment == nil {
		return nil
	}

	// Load course to get requested course item splitters
	var course *models.Course
	if err := dbRef.
		Select("auto_bonus_order").
		First(&course, courseID).Error; err != nil {
		return &common.ErrorResponse{
			Code:    404,
			Message: "Failed to fetch course",
			Details: err.Error(),
		}
	}

	// Load all results for the student (Preload with CourseItem to load required min and possible max)
	var allResults []*models.CourseItemResult
	if err := dbRef.
		Where("course_id = ?", courseID).
		Where("student_id = ?", studentID).
		InnerJoins("CourseItem").
		Find(&allResults).Error; err != nil {
		return &common.ErrorResponse{
			Code:    404,
			Message: "Failed to fetch student results",
			Details: err.Error(),
		}
	}

	if len(allResults) == 0 {
		return nil
	}

	pointsLeftToSplit := bonusPointAssignment.Points

	// Firstly null out all assigned autoBonusPoints and recalculate total points
	for _, result := range allResults {
		result.AutoBonusPoints = 0
		result.PointsTotal = result.Points + result.BonusPoints
	}

	for _, bonusAssignmentCourseItemID := range course.AutoBonusOrder {
		if pointsLeftToSplit > 0 {
			for _, result := range allResults {
				if result.CourseItemID == bonusAssignmentCourseItemID && result.Selected {
					if result.PointsTotal > float64(result.CourseItem.PointsMin) {
						// Minimumm is acquired so we can start splitting of points
						missingPoints := float64(result.CourseItem.PointsMax) - result.PointsTotal
						addingPoints := utils.Round(min(missingPoints, pointsLeftToSplit), 2)

						pointsLeftToSplit = utils.Round(pointsLeftToSplit-addingPoints, 2)
						result.AutoBonusPoints = addingPoints
						result.PointsTotal = utils.Round(result.Points+result.BonusPoints+result.AutoBonusPoints, 2)
					}
					break
				}
			}
		}
	}

	if err := dbRef.Save(&allResults).Error; err != nil {
		return &common.ErrorResponse{
			Code:    404,
			Message: "Failed to save results",
			Details: err.Error(),
		}
	}

	return nil
}
