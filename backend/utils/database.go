package utils

import (
	"log"

	"elogika.vsb.cz/backend/modules/common"
	"gorm.io/gorm"
)

func Transaction(dbRef *gorm.DB, f func(tx *gorm.DB) error) *common.ErrorResponse {
	err := dbRef.Transaction(f)
	// Use type assertion to cast to ErrorResponse
	if errRes, ok := err.(*common.ErrorResponse); ok {
		return errRes
	} else if err != nil {
		return &common.ErrorResponse{
			Code:    500,
			Message: err.Error(),
		}

		// It's a different kind of error
		log.Println(err.Error())
		return &common.ErrorResponse{
			Code:    500,
			Message: "Database transaction failed",
			Details: "Error object is not convertable",
		}
	} else {
		return nil
	}
}
