package inbus

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/utils"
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
// the elogika evidence service.
func (api *InbusClient) GetAttendance(login string, subjectVersionId uint, semesterId uint) (*StudentAttendance, *common.ErrorResponse) {
	endpoint := fmt.Sprintf(
		"%sapi/student/%s/%d/%d",
		initializers.GlobalAppConfig.ATTENDANCE_BASE_URL,
		url.PathEscape(login),
		subjectVersionId,
		semesterId,
	)
	utils.DebugPrintJSON(endpoint)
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
	utils.DebugPrintJSON(resp.Body)
	if err := json.NewDecoder(resp.Body).Decode(&attendance); err != nil {
		return nil, &common.ErrorResponse{
			Code:    500,
			Message: "Failed to load attendance",
			Details: "decode error: " + err.Error(),
		}
	}

	return &attendance, nil
}
