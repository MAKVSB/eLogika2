package utils

import (
	"time"

	"elogika.vsb.cz/backend/modules/common"
)

// ValidateTimeRange checks that an optional time range is sane.
// A nil value means, that the range is not limited on that side, therefore it is always valid.
func ValidateTimeRange(timeFrom *time.Time, timeTo *time.Time) *common.ErrorResponse {
	if timeFrom != nil && timeTo != nil && timeFrom.After(*timeTo) {
		return &common.ErrorResponse{
			Code:    422,
			Message: "Validation failed",
			Details: "timeFrom must not be after timeTo",
		}
	}
	return nil
}
