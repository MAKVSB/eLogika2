//go:build !nofirebase
// +build !nofirebase

package services

import (
	"bytes"
	"context"
	"errors"
	"log"
	"text/template"
	"time"

	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/repositories"
	"elogika.vsb.cz/backend/utils"
	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/messaging"
	"google.golang.org/api/option"
	"gorm.io/gorm"
)

type NotificationServiceI interface {
	ReserveBatch(batchSize int) ([]*models.Notification, error)
	SendBatch()
	SendNotificationSync(dbRef *gorm.DB, notif *models.Notification) error
	SendNotificationAsync(dbRef *gorm.DB, notif *models.Notification) error
}

type notificationService struct {
	NotificationRepo repositories.NotificationRepositoryI
	fcmClient        *messaging.Client
}

func NewNotificationService(NotificationRepo repositories.NotificationRepositoryI) NotificationServiceI {
	// Initialize the App using your service account JSON
	opt := option.WithAuthCredentialsFile("service_account", "service-account.json")
	app, err := firebase.NewApp(context.Background(), nil, opt)
	if err != nil {
		log.Printf("error initializing app: %v\n", err)
	}

	// Get the Messaging client
	client, err := app.Messaging(context.Background())
	if err != nil {
		log.Printf("error getting Messaging client: %v\n", err)
	}

	return &notificationService{
		NotificationRepo: NotificationRepo,
		fcmClient:        client,
	}
}

func (s *notificationService) ReserveBatch(batchSize int) ([]*models.Notification, error) {
	var notes []*models.Notification

	query := `
        UPDATE TOP (?) n
        SET state = 'PROCESSING', 
            updated_at = GETDATE()
        OUTPUT inserted.*
        FROM notifications n WITH (UPDLOCK, READPAST)
        WHERE state = 'pending'
    `

	err := initializers.DB.Raw(query, batchSize).Scan(&notes).Error
	return notes, err
}

func (s *notificationService) SendBatch() {
	// 1. Vyzvedni si batch (rychlá operace, hned commitne v MSSQL)
	batch, err := s.ReserveBatch(50)
	if err != nil || len(batch) == 0 {
		return
	}

	for _, note := range batch {
		// 2. Samotné odeslání (Trvá dlouho, ale tabulka NENÍ zamknutá)
		err := s.sendNotification(note)

		// 3. Update statusu pro konkrétní zprávu
		status := enums.NotificationQueueStatusSent
		if err != nil {
			status = enums.NotificationQueueStatusPending
		}

		initializers.DB.Model(&models.Notification{}).Where("id = ?", note.ID).Updates(map[string]interface{}{
			"state": status,
		})
	}
}

func RenderTemplate(tmplStr string, data any) (string, error) {
	tmpl, err := template.New("mail").Parse(tmplStr)
	if err != nil {
		return "", err
	}

	var buf bytes.Buffer
	err = tmpl.Execute(&buf, data)
	if err != nil {
		return "", err
	}

	return buf.String(), nil
}

func (s *notificationService) sendNotification(notif *models.Notification) error {
	return utils.Transaction(initializers.DB, func(tx *gorm.DB) error {
		var user models.User
		if err := tx.Preload("PushTokens").Find(&user, notif.UserID).Error; err != nil {
			return err
		}

		var notifData enums.NotificationEventI
		courseId, notifData, err := notif.GetNotificationData()
		if err != nil {
			return err
		}

		// Email
		if s.serviceIncludesType(user.Notification.Email, notif.Type) {
			subjectTmplStr, bodyTmplStr := notifData.GetMailTemplate("cs")

			subject, err := RenderTemplate(subjectTmplStr, notifData)
			if err != nil {
				return err
			}
			body, err := RenderTemplate(bodyTmplStr, notifData)
			if err != nil {
				return err
			}

			email := models.EmailMessage{
				CourseID:     &courseId,
				Subject:      subject,
				Body:         body,
				ScheduledFor: time.Now(),
			}
			if err := tx.Save(&email).Error; err != nil {
				return &common.ErrorResponse{
					Code:    500,
					Message: "Failed to save email",
				}
			}

			recipient := &models.EmailRecipient{
				MessageID:       email.ID,
				RecipientID:     user.ID,
				EmailAddress:    user.Email,
				Status:          enums.EmailQueueStatusPending,
				LastSendAttempt: nil,
				RetryCount:      0,
				EventLog:        []models.EmailRecipientEvent{},
			}

			if err := tx.Save(&recipient).Error; err != nil {
				return &common.ErrorResponse{
					Code:    500,
					Message: "Failed to save email",
				}
			}
		}

		// Push
		if s.serviceIncludesType(user.Notification.Push, notif.Type) {
			if s.fcmClient != nil {
				pushNotification, url := notifData.GetPush("cs")

				message := &messaging.MulticastMessage{
					Tokens: StringifyPushTokens(user.PushTokens),
					Notification: &messaging.Notification{
						Title: pushNotification.Title,
						Body:  pushNotification.Body,
					},
					Webpush: &messaging.WebpushConfig{
						FCMOptions: &messaging.WebpushFCMOptions{
							Link: "https://elogika.vsb.cz/new/redirect?" + url,
						},
					},
				}

				fcmRes, err := s.fcmClient.SendEachForMulticast(context.Background(), message)
				if err != nil {
					return errors.New("failed to send push notification")
				}

				for j, res := range fcmRes.Responses {
					// Responses are aligned with the tokens that were sent.
					if j >= len(user.PushTokens) {
						break
					}

					if messaging.IsUnregistered(res.Error) {
						if err := tx.Delete(&user.PushTokens[j]).Error; err != nil {
							// void error (it just keeps database messy in the worst case, but still in correct state)
						}
					}
				}
			}
		}

		return nil
	})
}

func (s *notificationService) serviceIncludesType(events []enums.NotificationEventEnum, typ enums.NotificationEventEnum) bool {
	for _, v := range events {
		if v == typ {
			return true
		}
	}
	return false
}

func StringifyPushTokens(pushTokens []*models.PushToken) []string {
	length := min(len(pushTokens), 500)
	strings := make([]string, length)
	for i, pushTokens := range pushTokens {
		if i == length {
			break
		}
		strings[i] = pushTokens.Token
	}

	return strings
}

func (s *notificationService) SendNotificationSync(dbRef *gorm.DB, notif *models.Notification) error {
	notif.State = enums.NotificationQueueStatusProcessing
	notif.ReadAt = nil
	if err := dbRef.Save(&notif).Error; err != nil {
		return err
	}

	err := s.sendNotification(notif)
	if err == nil {
		notif.State = enums.NotificationQueueStatusSent
	} else {
		notif.State = enums.NotificationQueueStatusPending
	}

	dbRef.Model(&models.Notification{}).Where("id = ?", notif.ID).Updates(map[string]interface{}{
		"state": notif.State,
	})

	return nil
}

func (s *notificationService) SendNotificationAsync(dbRef *gorm.DB, notif *models.Notification) error {
	notif.State = enums.NotificationQueueStatusPending
	notif.ReadAt = nil
	if err := dbRef.Save(&notif).Error; err != nil {
		return err
	}
	return nil
}
