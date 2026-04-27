package repositories

type NotificationRepositoryI interface {
}

type notificationRepository struct{}

func NewNotificationRepository() NotificationRepositoryI {
	return &notificationRepository{}
}
