package enums

import (
	"strconv"
	"strings"
)

// PushNotification is a transport-agnostic push notification payload.
// It is used instead of the Firebase Messaging type so the notification
// domain does not depend on the full Firebase SDK.
type PushNotification struct {
	Title string
	Body  string
}

type NotificationEventI interface {
	GetMailTemplate(lang string) (string, string)
	GetPush(lang string) (*PushNotification, string)
}

type NotificationEventEnum string

// #region NotificationEventGradeChanged
const NotificationEventGradeChanged NotificationEventEnum = "GRADE_CHANGED"

type NotificationEventGradeChangedData struct {
	TutorName      string
	CourseID       uint
	CourseName     string
	CourseItemName string
	TermName       string
	Result         float64
	Url            string `json:"-"`
}

// FormattedResult renders Result for notification templates, always with a decimal comma
// (e.g. "12,5") regardless of the notification language.
func (n NotificationEventGradeChangedData) FormattedResult() string {
	return strings.Replace(strconv.FormatFloat(n.Result, 'f', -1, 64), ".", ",", 1)
}

func (n NotificationEventGradeChangedData) GetMailTemplate(lang string) (string, string) {
	switch lang {
	case "cs":
		return "eLogika - Změna výsledků úkolu", strings.Join([]string{
			"Dobrý den,",
			"Pedagog {{.TutorName}} Vám změnil výsledek úkolu. Jedná se o:",
			"",
			"Předmět: {{.CourseName}}",
			"Úkol: {{.CourseItemName}}",
			"Termín: {{.TermName}}",
			"Výsledek: {{.FormattedResult}}",
			"",
			"Tento e-mail je pouze informativní, prosím, neodpovídejte na něj.",
			"",
			"S pozdravem,",
			"Systém eLogika",
		}, "\n")

	default:
		return "eLogika - Assignment Result Updated", strings.Join([]string{
			"Dear Student,",
			"The instructor {{.TutorName}} has updated your assignment result. Details follow:",
			"",
			"Course: {{.CourseName}}",
			"Assignment: {{.CourseItemName}}",
			"Term: {{.TermName}}",
			"Result: {{.FormattedResult}}",
			"",
			"This is an automated notification. Please do not reply to this email.",
			"",
			"Best regards,",
			"eLogika",
		}, "\n")
	}
}

func (n NotificationEventGradeChangedData) GetPush(lang string) (*PushNotification, string) {
	switch lang {
	case "cs":
		return &PushNotification{
			Title: "Změna výsledku",
			Body:  "Vyučující změnil výsledek testu, nebo aktivity",
		}, n.Url
	default:
		return &PushNotification{
			Title: "Result Updated",
			Body:  "The instructor has updated a test or activity result.",
		}, n.Url
	}
}

// #endregion NotificationEventGradeChanged
// #region type NotificationEventRecognizerReport
const NotificationEventRecognizerReport NotificationEventEnum = "RECOGNIZER_REPORT"

type NotificationEventRecognizerReportData struct {
	StudentName    string
	CourseID       uint
	CourseName     string
	CourseItemID   uint
	CourseItemName string
	TermName       string
	TestID         uint
	TestInstanceID uint
	Url            string `json:"-"`
}

func (n NotificationEventRecognizerReportData) GetMailTemplate(lang string) (string, string) {
	switch lang {
	case "cs":
		return "eLogika - Nahlášení chyby rozpoznání", strings.Join([]string{
			"Dobrý den,",
			"Student {{.StudentName}} Vám nahlásil chybu v rozpoznání testu. Jedná se o:",

			"Předmět: {{.CourseName}}",
			"Úkol: {{.CourseItemName}}",
			"Termín: {{.TermName}}",
			"",
			"Na test lze přistoupit tímto odkazem: https://elogika.vsb.cz/new/redirect?{{.Url}}",
			"",
			"Tento e-mail je pouze informativní, prosím, neodpovídejte na něj.",
			"",
			"S pozdravem,",
			"Systém eLogika`",
		}, "\n")
	default:
		return "eLogika - Test Recognition Error Reported", strings.Join([]string{
			"Dear Instructor,",
			"Student {{.StudentName}} has reported a test recognition error. Details follow:",
			"",
			"Course: {{.CourseName}}",
			"Assignment: {{.CourseItemName}}",
			"Term: {{.TermName}}",
			"",
			"You can access the test via the following link: https://elogika.vsb.cz/new/redirect?{{.Url}}",
			"",
			"This is an automated notification. Please do not reply to this email.",
			"",
			"Best regards,",
			"eLogika System",
		}, "\n")
	}
}

func (n NotificationEventRecognizerReportData) GetPush(lang string) (*PushNotification, string) {
	switch lang {
	case "cs":
		return &PushNotification{
			Title: "Student nahlásil chybu rozpoznání",
		}, n.Url
	default:
		return &PushNotification{
			Title: "Student reported a recognition error",
		}, n.Url
	}
}

// #endregion type NotificationEventRecognizerReport

var NotificationEventEnumAll = []NotificationEventEnum{
	NotificationEventGradeChanged,
	NotificationEventRecognizerReport,
}

func (w NotificationEventEnum) TSName() string {
	switch w {
	case NotificationEventGradeChanged:
		return "GRADE_CHANGED"
	case NotificationEventRecognizerReport:
		return "RECOGNIZER_REPORT"
	default:
		return "???"
	}
}
