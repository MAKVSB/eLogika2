package inbus

import (
	"time"

	"github.com/jellydator/ttlcache/v3"
)

const attendanceCacheTTL = 30 * time.Minute

type attendanceKey struct {
	login            string
	subjectVersionId uint
	semesterId       uint
}

// Values are stored by value so callers can cap their copy without touching the cached entry.
// Touch on hit is disabled so a frequently viewed entry still expires.
func newAttendanceCache() *ttlcache.Cache[attendanceKey, StudentAttendance] {
	return ttlcache.New[attendanceKey, StudentAttendance](
		ttlcache.WithTTL[attendanceKey, StudentAttendance](attendanceCacheTTL),
		ttlcache.WithDisableTouchOnHit[attendanceKey, StudentAttendance](),
	)
}
