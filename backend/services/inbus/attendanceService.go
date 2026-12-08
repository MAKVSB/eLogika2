package inbus

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sync"
	"time"

	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/modules/common"
	"github.com/jellydator/ttlcache/v3"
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
// since that subject actually started teaching (see elapsedWeeksFor).
func (api *InbusClient) GetAttendance(login string, subjectVersionId uint, semesterId uint) (*StudentAttendance, *common.ErrorResponse) {
	attendance, err := api.cachedAttendance(login, subjectVersionId, semesterId)
	if err != nil {
		return nil, err
	}

	capAttendanceTotals(&attendance, api.elapsedWeeksFor(subjectVersionId, semesterId))

	return &attendance, nil
}

// attendanceBatchConcurrency caps how many evidence service requests a single batch runs at
// once, so a large class doesn't flood the evidence service.
const attendanceBatchConcurrency = 8

// GetAttendanceBatch loads attendance for several students in the same subject version and
// semester, e.g. for a tutor viewing a whole class. Per-student lookups run in parallel (at
// most attendanceBatchConcurrency at a time), alongside the elapsed-weeks lookup, which is
// resolved once and reused for every student.
//
// A student whose evidence lookup fails is left out of the returned map rather than failing
// the whole batch, so one missing/unknown login doesn't block everyone else's data.
func (api *InbusClient) GetAttendanceBatch(logins []string, subjectVersionId uint, semesterId uint) (map[string]*StudentAttendance, *common.ErrorResponse) {
	var (
		wg           sync.WaitGroup
		mu           sync.Mutex
		elapsedWeeks *uint
		fetched      = make(map[string]StudentAttendance, len(logins))
		sem          = make(chan struct{}, attendanceBatchConcurrency)
	)

	wg.Go(func() {
		elapsedWeeks = api.elapsedWeeksFor(subjectVersionId, semesterId)
	})

	for _, login := range logins {
		wg.Go(func() {
			sem <- struct{}{}
			defer func() { <-sem }()

			attendance, err := api.cachedAttendance(login, subjectVersionId, semesterId)
			if err != nil {
				return
			}

			mu.Lock()
			fetched[login] = attendance
			mu.Unlock()
		})
	}

	wg.Wait()

	result := make(map[string]*StudentAttendance, len(fetched))
	for login, attendance := range fetched {
		capAttendanceTotals(&attendance, elapsedWeeks)
		result[login] = &attendance
	}

	return result, nil
}

func (api *InbusClient) elapsedWeeksFor(subjectVersionId uint, semesterId uint) *uint {
	earliest, ok := api.firstTeachingDate(subjectVersionId, semesterId)
	if !ok {
		return nil
	}

	days := time.Since(earliest).Hours() / 24
	if days < 0 {
		return nil
	}

	weeks := uint(days/7) + 1
	return &weeks
}

func (api *InbusClient) firstTeachingDate(subjectVersionId uint, semesterId uint) (time.Time, bool) {
	return api.scheduleStartCache.Get(subjectVersionId, semesterId)
}

// loadFirstTeachingDate is the (uncached) Inbus schedule fetch behind firstTeachingDate.
func (api *InbusClient) loadFirstTeachingDate(subjectVersionId uint, semesterId uint) (time.Time, bool) {
	activities, errResp := api.GetConcreteActivities(subjectVersionId, &semesterId)
	if errResp != nil || activities == nil {
		return time.Time{}, false
	}

	var earliest time.Time
	found := false
	for _, activity := range *activities {
		for _, date := range activity.Dates() {
			if !found || date.Before(earliest) {
				earliest = date
				found = true
			}
		}
	}

	return earliest, found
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

// Failed lookups are not cached, so an evidence outage doesn't hide data for the whole TTL.
func (api *InbusClient) cachedAttendance(login string, subjectVersionId uint, semesterId uint) (StudentAttendance, *common.ErrorResponse) {
	key := attendanceKey{login: login, subjectVersionId: subjectVersionId, semesterId: semesterId}
	if item := api.attendanceCache.Get(key); item != nil {
		return item.Value(), nil
	}

	attendance, err := api.fetchAttendance(login, subjectVersionId, semesterId)
	if err != nil {
		return StudentAttendance{}, err
	}

	api.attendanceCache.Set(key, *attendance, ttlcache.DefaultTTL)
	return *attendance, nil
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
