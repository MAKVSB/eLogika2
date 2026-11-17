package inbus

import (
	"net/url"

	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common"
)

type InbusClientI interface {
	DoRequest(endpoint string, params url.Values, result interface{}) error
	GetSemesterFromDate(date string) (*InbusSemester, *common.ErrorResponse)
	GetSubjectVersionFromcode(code string) (*SubjectVersion, *common.ErrorResponse)
	ResolveCourseImportOptions(options models.CourseImportOptions) (models.CourseImportOptions, *common.ErrorResponse)
	GetConcreteActivities(subjectVersionId uint, semesterId *uint) (*[]*ConcreteActivity, *common.ErrorResponse)
	GetConcreteActivityStudents(concreteActivityId uint) (*[]*StudyRelation, *common.ErrorResponse)
	GetSubjectVersionStudents(subjectVersionId uint, semesterId uint) (*[]*StudyRelation, *common.ErrorResponse)
	GetUserIdentity(personId uint) (*UserIdentity, *common.ErrorResponse)
	GetUserIdentityByLogin(login string) (*UserIdentity, *common.ErrorResponse)
	GetAttendance(login string, subjectVersionId uint, semesterId uint, semesterDate string) (*StudentAttendance, *common.ErrorResponse)
	GetAttendanceBatch(logins []string, subjectVersionId uint, semesterId uint, semesterDate string) (map[string]*StudentAttendance, *common.ErrorResponse)
}
