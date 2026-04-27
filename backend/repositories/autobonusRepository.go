package repositories

import (
	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common"
	"gorm.io/gorm"
)

type AutobonusRepositoryI interface {
	GetAutobonusForStudent(
		dbRef *gorm.DB,
		courseID uint,
		studentID uint,
	) (*models.AutoBonusAssignment, *common.ErrorResponse)
}

type autobonusRepository struct{}

func NewAutobonusRepository() AutobonusRepositoryI {
	return &autobonusRepository{}
}

func (r *autobonusRepository) GetAutobonusForStudent(
	dbRef *gorm.DB,
	courseID uint,
	studentID uint,
) (*models.AutoBonusAssignment, *common.ErrorResponse) {
	query := dbRef.
		Where("course_id = ?", courseID).
		Where("student_id = ?", studentID)

	var autoBonus *models.AutoBonusAssignment
	if err := query.
		Find(&autoBonus).Error; err != nil {
		return nil, &common.ErrorResponse{
			Code:    404,
			Message: "Failed to fetch autoBonus",
			Details: err.Error(),
		}
	}

	if autoBonus == nil || autoBonus.ID == 0 {
		return nil, nil
	}

	return autoBonus, nil
}
