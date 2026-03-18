package services

import (
	"context"
	"errors"
	"sync"
	"time"

	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/repositories"
	"elogika.vsb.cz/backend/utils/certstore"
	"golang.org/x/time/rate"

	"github.com/wneessen/go-mail"
)

type MailSenderService struct {
	emailRepo *repositories.EmailRepository
	limiter   *rate.Limiter
	mu        sync.Mutex
}

func NewMailSenderService(emailRepo *repositories.EmailRepository) *MailSenderService {
	mailSenderService := &MailSenderService{
		emailRepo: emailRepo,
	}
	mailSenderService.Init()
	return mailSenderService
}

func (ms *MailSenderService) Init() {
	ms.limiter = rate.NewLimiter(
		rate.Limit(initializers.GlobalAppConfig.EMAIL_RPS),
		int(initializers.GlobalAppConfig.EMAIL_BURST),
	)
}

func (ms *MailSenderService) RunJanitor(ctx context.Context) {
	ms.emailRepo.RecoverStuckEmails(initializers.DB.WithContext(ctx), -time.Minute*15)
}

func (ms *MailSenderService) RunSending(ctx context.Context) {
	emailBatch, err := ms.emailRepo.LoadBatch(initializers.DB.WithContext(ctx))
	if err != nil {
		panic(err)
	}
	for _, rec := range emailBatch {
		go ms.sendWithRateLimit(rec)
	}
}

func (ms *MailSenderService) sendWithRateLimit(rec models.EmailRecipient) {
	limiter := ms.limiter

	// Wait for the sliding window slot
	// This blocks the goroutine until the limit allows it
	if err := limiter.Wait(context.Background()); err != nil {
		return
	}

	err := ms.executeSMTPSend(rec)

	now := time.Now()
	rec.LastSendAttempt = &now
	if err != nil {
		rec.RetryCount += 1
		rec.EventLog = append(rec.EventLog, models.EmailRecipientEvent{
			Time:    now,
			Message: err.Error(),
		})
		if rec.RetryCount >= 5 {
			rec.Status = enums.EmailQueueStatusFailed
		} else {
			rec.Status = enums.EmailQueueStatusPending
		}
	} else {
		rec.EventLog = append(rec.EventLog, models.EmailRecipientEvent{
			Time:    now,
			Message: "Sent successfully",
		})
		rec.Status = enums.EmailQueueStatusSent
	}

	if err := initializers.DB.Save(&rec).Error; err != nil {
		panic(err)
	}

}

func (s *MailSenderService) executeSMTPSend(rec models.EmailRecipient) error {
	client, err := mail.NewClient(
		initializers.GlobalAppConfig.SMTP_HOST,
		mail.WithTLSPortPolicy(mail.TLSMandatory),
		mail.WithSMTPAuth(mail.SMTPAuthAutoDiscover),
		mail.WithUsername(initializers.GlobalAppConfig.SMTP_USER),
		mail.WithPassword(initializers.GlobalAppConfig.SMTP_PASS),
	)
	if err != nil {
		return errors.New("failed to create mail client: " + err.Error())
	}

	message := mail.NewMsg()
	if err := message.EnvelopeFrom(initializers.GlobalAppConfig.SMTP_FROM); err != nil {
		return errors.New("failed to set ENVELOPER-FROM address: " + err.Error())
	}
	if err := message.From(initializers.GlobalAppConfig.SMTP_FROM); err != nil {
		return errors.New("failed to set FROM address: " + err.Error())
	}
	if err := message.To(rec.EmailAddress); err != nil {
		return errors.New("failed to set TO address: " + err.Error())
	}
	if err := message.ReplyTo(rec.Message.ReplyTo); err != nil {
		return errors.New("failed to set REPLYTO address: " + err.Error())
	}

	message.SetDate()
	message.Subject(rec.Message.Subject)
	message.SetBodyString(mail.TypeTextPlain, rec.Message.Body)

	if initializers.GlobalAppConfig.PROTOCOL == "https" {
		keypair, err := certstore.LoadCertCommon(initializers.GlobalAppConfig.CERTPATH, initializers.GlobalAppConfig.CERTPASS)
		if err != nil {
			return errors.New("failed to load certificates: " + err.Error())
		}

		if err = message.SignWithTLSCertificate(keypair); err != nil {
			return errors.New("failed to sign message: " + err.Error())
		}
	}

	if err := client.DialAndSend(message); err != nil {
		return errors.New("failed to deliver mail: " + err.Error())
	}
	return nil
}
