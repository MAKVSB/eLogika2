package services

import (
	"context"
	"errors"
	"fmt"
	"io"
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

// #region mailSender
// mailSender encapsulates the SMTP connection state for a specific school/tenant.
type mailSender struct {
	client     *mail.Client
	mu         sync.Mutex    // Ensures only one goroutine sends at a time.
	limiter    *rate.Limiter // Controls the sending rate (RPS).
	msgCount   int           // Number of messages sent in the current session.
	maxPerConn int           // Message limit per connection (to prevent server disconnection).

	// Copy of configuration data for reconnection.
	host string
	port int
	user string
	pass string
	from string
}

// NewmailSender creates a new sender instance with its own rate limiter.
func NewmailSender(host string, port int, user, pass string, rps int, from string) *mailSender {
	return &mailSender{
		host:       host,
		port:       port,
		user:       user,
		pass:       pass,
		from:       from,
		limiter:    rate.NewLimiter(rate.Every(time.Second/time.Duration(rps)), 1),
		maxPerConn: 50, // Proactively renew the session after 50 messages.
	}
}

// connect establishes a new SMTP connection using the go-mail library.
func (s *mailSender) connect(ctx context.Context) error {
	// If a client already exists, attempt to close it gracefully.
	if s.client != nil {
		_ = s.client.Close()
	}

	// Client configuration (STARTTLS is default in go-mail if the port matches).
	c, err := mail.NewClient(s.host,
		mail.WithPort(s.port),
		mail.WithSMTPAuth(mail.SMTPAuthPlain),
		mail.WithUsername(s.user),
		mail.WithPassword(s.pass),
		mail.WithTimeout(10*time.Second),
	)
	if err != nil {
		return fmt.Errorf("failed to create mail client: %w", err)
	}

	s.client = c
	s.msgCount = 0
	return nil
}

// Send performs a safe email dispatch with connection and rate limit checks.
func (s *mailSender) Send(ctx context.Context, msg *mail.Msg) error {
	// 1. Wait for the rate limiter (executed outside the mutex lock).
	if err := s.limiter.Wait(ctx); err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	// 2. Check if a (re)connect is required.
	if s.client == nil || s.msgCount >= s.maxPerConn {
		if err := s.connect(ctx); err != nil {
			return err
		}
	}

	// 3. Attempt to send the message.
	err := s.client.DialAndSendWithContext(ctx, msg)

	// 4. Detect closed connection and perform one retry attempt.
	if err != nil && (errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF)) {
		if err := s.connect(ctx); err == nil {
			err = s.client.DialAndSendWithContext(ctx, msg)
			if err != nil {
				return err
			}
		}
	}

	if err == nil {
		s.msgCount++
	}

	return err
}

// Close gracefully terminates the SMTP session.
func (s *mailSender) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.client != nil {
		err := s.client.Close()
		s.client = nil
		return err
	}
	return nil
}

// #endregion mailSender

// #region mainManager
type mailManager struct {
	senders map[uint]*mailSender
	mu      sync.RWMutex
}

func CreateMailManager() mailManager {
	return mailManager{
		senders: map[uint]*mailSender{
			0: {
				mu: sync.Mutex{},
				limiter: rate.NewLimiter(
					rate.Limit(initializers.GlobalAppConfig.EMAIL_RPS),
					int(initializers.GlobalAppConfig.EMAIL_BURST),
				),
				maxPerConn: 50,
				host:       initializers.GlobalAppConfig.SMTP_HOST,
				port:       int(initializers.GlobalAppConfig.SMTP_PORT),
				user:       initializers.GlobalAppConfig.SMTP_USER,
				pass:       initializers.GlobalAppConfig.SMTP_PASS,
				from:       initializers.GlobalAppConfig.SMTP_FROM,
			},
		},
	}
}

func (mm *mailManager) getMailSender(tenantId *uint) *mailSender {
	if tenantId != nil {
		res, ok := mm.senders[*tenantId]
		if ok {
			return res
		} else {
			// Implement loading data for each school once multi-schol is implemented eventually
		}
	}
	return mm.senders[uint(0)]
}
func (mm *mailManager) sendWithRateLimit(rec models.EmailRecipient) {
	// TODO replace nil with school id once multi-school is implemented
	mailSender := mm.getMailSender(nil)

	// Wait for the sliding window slot
	// This blocks the goroutine until the limit allows it
	if err := mailSender.limiter.Wait(context.Background()); err != nil {
		return
	}

	err := mm.executeSMTPSend(rec, mailSender)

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

func (s *mailManager) executeSMTPSend(rec models.EmailRecipient, mailSender *mailSender) error {
	message := mail.NewMsg()
	if err := message.EnvelopeFrom(mailSender.from); err != nil {
		return errors.New("failed to set ENVELOPER-FROM address: " + err.Error())
	}
	if err := message.From(mailSender.from); err != nil {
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

	if err := mailSender.Send(context.Background(), message); err != nil {
		return errors.New("failed to deliver mail: " + err.Error())
	}
	return nil
}

// #endregion mailManager

type MailSenderServiceI interface {
	RunJanitor(ctx context.Context)
	RunSending(ctx context.Context)
}

type MailSenderService struct {
	emailRepo repositories.EmailRepositoryI
}

func NewMailSenderService(emailRepo repositories.EmailRepositoryI) MailSenderServiceI {
	return &MailSenderService{
		emailRepo: emailRepo,
	}
}

func (ms *MailSenderService) RunJanitor(ctx context.Context) {
	ms.emailRepo.RecoverStuckEmails(initializers.DB.WithContext(ctx), -time.Minute*15)
}

func (ms *MailSenderService) RunSending(ctx context.Context) {
	emailBatch, err := ms.emailRepo.LoadBatch(initializers.DB.WithContext(ctx))
	if err != nil {
		panic(err)
	}

	mailManager := CreateMailManager()
	for _, rec := range emailBatch {
		go mailManager.sendWithRateLimit(rec)
	}
}
