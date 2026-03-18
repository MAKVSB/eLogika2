package services

import (
	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/repositories"
	"gorm.io/gorm"
)

type MailService struct {
	emailRepo *repositories.EmailRepository
}

func NewMailService(emailRepo *repositories.EmailRepository) *MailService {
	return &MailService{
		emailRepo: emailRepo,
	}
}

func (r *MailService) RoleBasedFilter(
	dbRef *gorm.DB,
	courseId *uint,
	userRole enums.CourseUserRoleEnum,
	userId uint,
) (*func(*gorm.DB) *gorm.DB, *common.ErrorResponse) {
	switch userRole {
	case enums.CourseUserRoleAdmin:
		return nil, nil
	case enums.CourseUserRoleTutor:
		roleModifier := func(db *gorm.DB) *gorm.DB {
			return db.Where("(sender_id = ? OR sender_id IS NULL) AND course_id = ?", userId, courseId)
		}
		return &roleModifier, nil
	case enums.CourseUserRoleGarant:
		roleModifier := func(db *gorm.DB) *gorm.DB {
			return db.Where("sender_id = ? AND course_id = ?", userId, courseId)
		}
		return &roleModifier, nil
	case enums.CourseUserRoleStudent:
		return nil, &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
		}
	default:
		return nil, &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
		}
	}
}

func (r *MailService) GetSentEmail(
	dbRef *gorm.DB,
	emailId uint,
	courseId *uint,
	userId uint,
	userRole enums.CourseUserRoleEnum,
	filters *(func(*gorm.DB) *gorm.DB),
	full bool,
) (*models.EmailMessage, *common.ErrorResponse) {
	roleBasedModfifier, err := r.RoleBasedFilter(dbRef, courseId, userRole, userId)
	if err != nil {
		return nil, err
	}

	combinedModifier := func(db *gorm.DB) *gorm.DB {
		if filters != nil {
			db = (*filters)(db)
		}
		if roleBasedModfifier != nil {
			db = (*roleBasedModfifier)(db)
		}
		return db
	}

	return r.emailRepo.GetSentEmail(dbRef, emailId, &combinedModifier, full)
}

func (r *MailService) ListSentEmails(
	dbRef *gorm.DB,
	courseId *uint,
	userId uint,
	userRole enums.CourseUserRoleEnum,
	filters *(func(*gorm.DB) *gorm.DB),
	full bool,
	searchParams *common.SearchRequest,
) ([]*models.EmailMessage, int64, *common.ErrorResponse) {
	roleBasedModfifier, err := r.RoleBasedFilter(dbRef, courseId, userRole, userId)
	if err != nil {
		return nil, 0, err
	}

	combinedModifier := func(db *gorm.DB) *gorm.DB {
		if filters != nil {
			db = (*filters)(db)
		}
		if roleBasedModfifier != nil {
			db = (*roleBasedModfifier)(db)
		}
		return db
	}

	return r.emailRepo.ListSentEmails(dbRef, &combinedModifier, full, searchParams)
}

func (r *MailService) CheckCanSendMail(
	dbRef *gorm.DB,
	courseID *uint,
	userId uint,
	senderId uint,
	senderRole enums.CourseUserRoleEnum,
) (*models.User, *common.ErrorResponse) {
	var user *models.User
	if err := dbRef.
		First(&user, userId).Error; err != nil {
		return nil, &common.ErrorResponse{
			Code:    404,
			Message: "Failed to find user",
			Details: err.Error(),
		}
	}

	if senderRole == enums.CourseUserRoleAdmin {
		return user, nil
	}

	// GARANT, TUTOR ONLY

	var courseUser *models.CourseUser
	if err := dbRef.
		Select("id").
		Where("course_id = ?", courseID).
		Where("user_id = ?", userId).
		First(&courseUser).Error; err != nil {
		return nil, &common.ErrorResponse{
			Code:    404,
			Message: "Failed to find user relation",
			Details: err.Error(),
		}
	}

	if courseUser.ID == 0 {
		return nil, &common.ErrorResponse{
			Code:    404,
			Message: "User not in course",
		}
	}

	if senderRole == enums.CourseUserRoleGarant {
		return user, nil
	}

	// TUTOR ONLY

	courseSrv := NewCourseService(repositories.NewCourseRepository())
	tutoredClassIds, err := courseSrv.GetTutoredClassIDs(dbRef, *courseID, userId, senderRole)
	if err != nil {
		return nil, err
	}

	var classStudent *models.ClassStudent
	if err := dbRef.
		Model(&models.ClassStudent{}).
		Where("user_id = ?", userId).
		Where("class_id in ?", tutoredClassIds).
		First(&classStudent).Error; err != nil {
		return nil, &common.ErrorResponse{
			Code:    404,
			Message: "Failed to find email",
			Details: err.Error(),
		}
	}

	if classStudent.ID == 0 {
		return nil, &common.ErrorResponse{
			Code:    404,
			Message: "Failed to find email",
			Details: err.Error(),
		}
	}

	return user, nil
}

func (r *MailService) GetRecipient(
	dbRef *gorm.DB,
	courseId *uint,
	emailId uint,
	recipientId uint,
) (*models.EmailRecipient, *common.ErrorResponse) {
	return r.emailRepo.GetRecipient(dbRef, *courseId, emailId, recipientId)
}
