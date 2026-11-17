package inbus

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/modules/common"
)

// StudentAttendance is the attendance/evidence summary of a single student in a subject
// version/semester, as reported by the elogika evidence service.
type StudentAttendance struct {
	AttendedExercises uint `json:"attendedExercises"`
	TotalExercises    uint `json:"totalExercises"`
	AttendedLectures  uint `json:"attendedLectures"`
	TotalLectures     uint `json:"totalLectures"`
}

// attendanceHTTPClient is used for the evidence endpoint, which is a separate service from
// Inbus itself (different host, static bearer token instead of the Inbus OAuth2 client).
//
// Redirects are not followed: the evidence site falls back to redirecting to its own
// (SSO-protected, HTML) error/login page on auth or routing failures instead of returning a
// JSON error, which would otherwise surface as a confusing "invalid character '<'" decode
// error instead of the actual problem.
var attendanceHTTPClient = &http.Client{
	Timeout: 10 * time.Second,
	CheckRedirect: func(req *http.Request, via []*http.Request) error {
		return http.ErrUseLastResponse
	},
}

// GetAttendance loads a student's attendance for a subject version in a given semester from
// the elogika evidence service, and caps the reported totals at the number of weeks elapsed
// since the semester started (see elapsedWeeksFor).
func (api *InbusClient) GetAttendance(login string, subjectVersionId uint, semesterId uint, semesterDate string) (*StudentAttendance, *common.ErrorResponse) {
	attendance, err := api.fetchAttendance(login, subjectVersionId, semesterId)
	if err != nil {
		return nil, err
	}

	capAttendanceTotals(attendance, api.elapsedWeeksFor(semesterDate))

	return attendance, nil
}

// GetAttendanceBatch loads attendance for several students in the same subject version and
// semester, e.g. for a tutor viewing a whole class. The elapsed-weeks lookup (one extra Inbus
// call) happens once up front and is reused for every student, instead of once per student as
// a naive loop over GetAttendance would do.
//
// A student whose evidence lookup fails is left out of the returned map rather than failing
// the whole batch, so one missing/unknown login doesn't block everyone else's data.
func (api *InbusClient) GetAttendanceBatch(logins []string, subjectVersionId uint, semesterId uint, semesterDate string) (map[string]*StudentAttendance, *common.ErrorResponse) {
	elapsedWeeks := api.elapsedWeeksFor(semesterDate)

	result := make(map[string]*StudentAttendance, len(logins))
	for _, login := range logins {
		attendance, err := api.fetchAttendance(login, subjectVersionId, semesterId)
		if err != nil {
			continue
		}

		capAttendanceTotals(attendance, elapsedWeeks)
		result[login] = attendance
	}

	return result, nil
}

// elapsedWeeksFor resolves how many weeks have elapsed in the semester identified by
// semesterDate (the same date string used to resolve a semesterId via GetSemesterFromDate).
// It returns nil if semesterDate is empty or the semester/date could not be resolved, in
// which case callers should leave totals uncapped.
//
// The evidence service always reports the full-semester total, which makes the
// attended/total ratio look artificially low before the semester ends. The elapsed count
// lets callers only ever lower that total, never raise it above what the evidence service
// itself returned, so a semester that's long over still reports its real (full) total. This
// is an approximation (it assumes one weekly occurrence and does not know about
// cancelled/moved sessions) until the evidence service can report the elapsed count itself.
func (api *InbusClient) elapsedWeeksFor(semesterDate string) *uint {
	if semesterDate == "" {
		return nil
	}

	semester, err := api.GetSemesterFromDate(semesterDate)
	if err != nil {
		return nil
	}

	weeks, ok := semester.ElapsedWeeks()
	if !ok {
		return nil
	}

	return &weeks
}

// capAttendanceTotals lowers attendance's totals to elapsedWeeks when it is known and smaller,
// never raising them. A nil elapsedWeeks leaves attendance untouched.
func capAttendanceTotals(attendance *StudentAttendance, elapsedWeeks *uint) {
	if elapsedWeeks == nil {
		return
	}
	if *elapsedWeeks < attendance.TotalExercises {
		attendance.TotalExercises = *elapsedWeeks
	}
	if *elapsedWeeks < attendance.TotalLectures {
		attendance.TotalLectures = *elapsedWeeks
	}
}

// fetchAttendance performs the actual evidence service call for a single student, with no
// elapsed-weeks capping applied.
func (api *InbusClient) fetchAttendance(login string, subjectVersionId uint, semesterId uint) (*StudentAttendance, *common.ErrorResponse) {
	endpoint := fmt.Sprintf(
		"%sapi/student/%s/%d/%d",
		initializers.GlobalAppConfig.ATTENDANCE_BASE_URL,
		url.PathEscape(login),
		subjectVersionId,
		semesterId,
	)

	req, err := http.NewRequest("POST", endpoint, nil)
	if err != nil {
		return nil, &common.ErrorResponse{
			Code:    500,
			Message: "Failed to load attendance",
			Details: err.Error(),
		}
	}
	req.Header.Set("Authorization", "Bearer "+initializers.GlobalAppConfig.ATTENDANCE_TOKEN)

	resp, err := attendanceHTTPClient.Do(req)
	if err != nil {
		return nil, &common.ErrorResponse{
			Code:    500,
			Message: "Failed to load attendance",
			Details: err.Error(),
		}
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		details := "evidence error: " + resp.Status
		if location := resp.Header.Get("Location"); location != "" {
			details += ", redirected to " + location
		}
		return nil, &common.ErrorResponse{
			Code:    500,
			Message: "Failed to load attendance",
			Details: details,
		}
	}

	var attendance StudentAttendance
	if err := json.NewDecoder(resp.Body).Decode(&attendance); err != nil {
		return nil, &common.ErrorResponse{
			Code:    500,
			Message: "Failed to load attendance",
			Details: "decode error: " + err.Error(),
		}
	}

	return &attendance, nil
}
