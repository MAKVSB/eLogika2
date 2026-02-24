package services_test

import (
	"elogika.vsb.cz/backend/modules/common"
	"gorm.io/gorm"
)

func (ts *TestService) CheckNoInstanceActive(
	dbRef *gorm.DB,
	courseItemId uint,
	userId uint,
) *common.ErrorResponse {
	return ts.CheckNoInstanceActive(dbRef, courseItemId, userId)
}

func (ts *TestService) CheckNoInstanceReady(
	dbRef *gorm.DB,
	courseItemId uint,
	userId uint,
) *common.ErrorResponse {
	return ts.CheckNoInstanceReady(dbRef, courseItemId, userId)
}
