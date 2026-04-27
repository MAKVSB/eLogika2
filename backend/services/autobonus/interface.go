package services_autobonus

import (
	"elogika.vsb.cz/backend/modules/common"
	"gorm.io/gorm"
)

type AutobonusServiceI interface {
	SplitBonusPointsAllStudents(
		dbRef *gorm.DB,
		courseID uint,
	) *common.ErrorResponse
	SplitBonusPoints(
		dbRef *gorm.DB,
		courseID uint,
		studentID uint,
	) *common.ErrorResponse
}
