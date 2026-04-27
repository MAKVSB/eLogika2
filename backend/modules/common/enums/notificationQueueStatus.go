package enums

type NotificationQueueStatusEnum string

const (
	NotificationQueueStatusPending    NotificationQueueStatusEnum = "PENDING"
	NotificationQueueStatusProcessing NotificationQueueStatusEnum = "PROCESSING"
	NotificationQueueStatusSent       NotificationQueueStatusEnum = "SENT"
)

var NotificationQueueStatusEnumAll = []NotificationQueueStatusEnum{
	NotificationQueueStatusPending,
	NotificationQueueStatusProcessing,
	NotificationQueueStatusSent,
}

func (w NotificationQueueStatusEnum) TSName() string {
	switch w {
	case NotificationQueueStatusPending:
		return "PENDING"
	case NotificationQueueStatusProcessing:
		return "PROCESSING"
	case NotificationQueueStatusSent:
		return "SENT"
	default:
		return "???"
	}
}
