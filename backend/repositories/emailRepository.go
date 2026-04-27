package repositories

import (
	"time"

	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"gorm.io/gorm"
)

type EmailRepositoryI interface {
	RecoverStuckEmails(
		dbRef *gorm.DB,
		threshold time.Duration,
	)
	LoadBatch(
		dbRef *gorm.DB,
	) ([]models.EmailRecipient, error)
	GetSentEmail(
		dbRef *gorm.DB,
		emailId uint,
		filters *(func(*gorm.DB) *gorm.DB),
		full bool,
	) (*models.EmailMessage, *common.ErrorResponse)
	ListSentEmails(
		dbRef *gorm.DB,
		filters *(func(*gorm.DB) *gorm.DB),
		full bool,
		searchParams *common.SearchRequest,
	) ([]*models.EmailMessage, int64, *common.ErrorResponse)
	GetRecipient(
		dbRef *gorm.DB,
		courseId uint,
		emailId uint,
		recipientId uint,
	) (*models.EmailRecipient, *common.ErrorResponse)
}

type emailRepository struct{}

func NewEmailRepository() EmailRepositoryI {
	return &emailRepository{}
}

func (r *emailRepository) RecoverStuckEmails(
	dbRef *gorm.DB,
	threshold time.Duration,
) {
	time := time.Now().Add(threshold)

	// Reset stuck emails back to PENDING so the next worker pass picks them up
	dbRef.Model(&models.EmailRecipient{}).
		Where("status = ? AND updated_at < ?", enums.EmailQueueStatusProcessing, time).
		Updates(map[string]interface{}{
			"status":      enums.EmailQueueStatusPending,
			"retry_count": gorm.Expr("retry_count + 1"), // Increment retry count
		})
}

func (ms *emailRepository) LoadBatch(
	dbRef *gorm.DB,
) ([]models.EmailRecipient, error) {
	var recipients []models.EmailRecipient

	if err := dbRef.Transaction(func(tx *gorm.DB) error {
		if err := tx.Table(models.EmailRecipient{}.TableName()+" WITH (UPDLOCK, READPAST)").
			InnerJoins("Message").
			Where("email_recipients.status = ? ", enums.EmailQueueStatusPending).
			Where("Message.scheduled_for <= ?", time.Now()).
			Order("Message.scheduled_for ASC, email_recipients.last_send_attempt ASC").
			Limit(100).
			Find(&recipients).Error; err != nil {
			return err
		}

		// 2. UPDATE the same rows immediately
		ids := make([]uint, len(recipients))
		for i, e := range recipients {
			ids[i] = e.ID
		}

		return tx.Model(&models.EmailRecipient{}).
			Where("id IN ?", ids).
			Update("status", enums.EmailQueueStatusProcessing).Error
	}); err != nil {
		return nil, err
	}

	return recipients, nil
}

func (r *emailRepository) GetSentEmail(
	dbRef *gorm.DB,
	emailId uint,
	filters *(func(*gorm.DB) *gorm.DB),
	full bool,
) (*models.EmailMessage, *common.ErrorResponse) {
	query := dbRef.
		Model(&models.EmailMessage{}).
		Preload("Sender")

	if filters != nil {
		query = (*filters)(query)
	}

	if full {
		query = query.
			Preload("Recipients").
			Preload("Recipients.Recipient")
	}

	var emailMessage *models.EmailMessage
	if err := query.
		First(&emailMessage, emailId).Error; err != nil {
		return nil, &common.ErrorResponse{
			Code:    404,
			Message: "Failed to find email",
			Details: err.Error(),
		}
	}

	return emailMessage, nil
}

func (r *emailRepository) ListSentEmails(
	dbRef *gorm.DB,
	filters *(func(*gorm.DB) *gorm.DB),
	full bool,
	searchParams *common.SearchRequest,
) ([]*models.EmailMessage, int64, *common.ErrorResponse) {
	var err *common.ErrorResponse
	query := dbRef.
		Model(&models.EmailMessage{}).
		Preload("Sender").
		Omit("body")

	if filters != nil {
		query = (*filters)(query)
	}

	if full {
	}

	// Apply filters, sorting, pagination
	if searchParams != nil {
		query, err = models.EmailMessage{}.ApplyFilters(query, searchParams.ColumnFilters, models.EmailMessage{}, map[string]interface{}{}, "")
		if err != nil {
			return nil, 0, err
		}
		query = models.EmailMessage{}.ApplySorting(query, searchParams.Sorting, "id DESC")
	}
	totalCount := models.EmailMessage{}.GetCount(query) // Gets count before pagination
	if searchParams != nil {
		query = models.EmailMessage{}.ApplyPagination(query, searchParams.Pagination)
	}

	var courseItems []*models.EmailMessage
	if err := query.
		Find(&courseItems).Error; err != nil {
		return nil, 0, &common.ErrorResponse{
			Code:    404,
			Message: "Failed to fetch emails",
			Details: err.Error(),
		}
	}

	return courseItems, totalCount, nil
}

func (r *emailRepository) GetRecipient(
	dbRef *gorm.DB,
	courseId uint,
	emailId uint,
	recipientId uint,
) (*models.EmailRecipient, *common.ErrorResponse) {
	query := dbRef.
		Model(&models.EmailRecipient{}).
		Where("message_id = ?", emailId).
		InnerJoins("Message", dbRef.Where("message.course_id = ?", courseId)).
		InnerJoins("Recipient")

	var emailRecipient *models.EmailRecipient
	if err := query.
		First(&emailRecipient, recipientId).Error; err != nil {
		return nil, &common.ErrorResponse{
			Code:    404,
			Message: "Failed to find email recipient",
			Details: err.Error(),
		}
	}

	return emailRecipient, nil
}
