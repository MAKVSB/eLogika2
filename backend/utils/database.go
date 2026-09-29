package utils

import (
	"errors"

	"elogika.vsb.cz/backend/modules/common"
	"gorm.io/gorm"
)

func Transaction(dbRef *gorm.DB, f func(tx *gorm.DB) error) *common.ErrorResponse {
	err := dbRef.Transaction(func(tx *gorm.DB) error {
		inner := f(tx)

		// The closure may return a *common.ErrorResponse directly. A nil one
		// is still a non-nil error interface, which would make gorm roll the
		// transaction back even though the work succeeded. Pass a real nil
		// through so gorm commits.
		var nilPtr *common.ErrorResponse
		if errors.Is(inner, nilPtr) {
			return nil
		}

		return inner
	})

	// Use type assertion to cast to ErrorResponse
	if errRes, ok := err.(*common.ErrorResponse); ok {
		return errRes
	} else if err != nil {
		return &common.ErrorResponse{
			Code:    500,
			Message: err.Error(),
		}
	}

	return nil
}
