package enums

type NotificationEventEnum string

const (
	NotificationEventGradeChanged NotificationEventEnum = "GRADE_CHANGED"
)

var NotificationEventEnumAll = []NotificationEventEnum{
	NotificationEventGradeChanged,
}

func (w NotificationEventEnum) TSName() string {
	switch w {
	case NotificationEventGradeChanged:
		return "GRADE_CHANGED"
	default:
		return "???"
	}
}
