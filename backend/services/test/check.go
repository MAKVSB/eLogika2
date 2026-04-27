package services_test

import (
	"elogika.vsb.cz/backend/modules/common"
	"gorm.io/gorm"
)

func (ts *testService) CheckNoInstanceActive(
	dbRef *gorm.DB,
	courseItemId uint,
	userId uint,
) *common.ErrorResponse {
	return ts.CheckNoInstanceActive(dbRef, courseItemId, userId)
}

func (ts *testService) CheckNoInstanceReady(
	dbRef *gorm.DB,
	courseItemId uint,
	userId uint,
) *common.ErrorResponse {
	return ts.CheckNoInstanceReady(dbRef, courseItemId, userId)
}
