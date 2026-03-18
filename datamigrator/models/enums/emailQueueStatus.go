package enums

type EmailQueueStatusEnum string

const (
	EmailQueueStatusNew        EmailQueueStatusEnum = "NEW"
	EmailQueueStatusPending    EmailQueueStatusEnum = "PENDING"
	EmailQueueStatusProcessing EmailQueueStatusEnum = "PROCESSING"
	EmailQueueStatusSent       EmailQueueStatusEnum = "SENT"
	EmailQueueStatusFailed     EmailQueueStatusEnum = "FAILED"
	EmailQueueStatusDeleted    EmailQueueStatusEnum = "DELETED"
)

var EmailQueueStatusEnumAll = []EmailQueueStatusEnum{
	EmailQueueStatusNew,
	EmailQueueStatusPending,
	EmailQueueStatusProcessing,
	EmailQueueStatusSent,
	EmailQueueStatusFailed,
	EmailQueueStatusDeleted,
}

func (w EmailQueueStatusEnum) TSName() string {
	switch w {
	case EmailQueueStatusNew:
		return "NEW"
	case EmailQueueStatusPending:
		return "PENDING"
	case EmailQueueStatusProcessing:
		return "PROCESSING"
	case EmailQueueStatusSent:
		return "SENT"
	case EmailQueueStatusFailed:
		return "FAILED"
	case EmailQueueStatusDeleted:
		return "DELETED"
	default:
		return "???"
	}
}
