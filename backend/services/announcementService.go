package services

import (
	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/repositories"
	"gorm.io/gorm"
)

type AnnouncementServiceI interface {
	GetAnnouncementByID(
		dbRef *gorm.DB,
		courseID *uint,
		accouncementID uint,
		userID uint,
		userRole enums.CourseUserRoleEnum,
		filters *(func(*gorm.DB) *gorm.DB),
		full bool,
		version *uint,
	) (*models.Announcement, *common.ErrorResponse)
	ListAnnouncements(
		dbRef *gorm.DB,
		courseID *uint,
		userID uint,
		userRole enums.CourseUserRoleEnum,
		filters *(func(*gorm.DB) *gorm.DB),
		full bool,
		searchParams *common.SearchRequest,
		onlyActive bool,
	) ([]*models.Announcement, int64, *common.ErrorResponse)
}

type announcementService struct {
	accouncementRepo repositories.AnnouncementRepositoryI
}

func NewAnnouncementService(accouncementRepo repositories.AnnouncementRepositoryI) AnnouncementServiceI {
	return &announcementService{accouncementRepo}
}

func (r *announcementService) GetAnnouncementByID(
	dbRef *gorm.DB,
	courseID *uint,
	accouncementID uint,
	userID uint,
	userRole enums.CourseUserRoleEnum,
	filters *(func(*gorm.DB) *gorm.DB),
	full bool,
	version *uint,
) (*models.Announcement, *common.ErrorResponse) {
	switch userRole {
	case enums.CourseUserRoleAdmin:
		modifier := func(db *gorm.DB) *gorm.DB {
			if filters != nil {
				db = (*filters)(db)
			}
			return db.Where("created_by_role = ?", userRole)
		}
		return r.accouncementRepo.GetAnnouncementByID(dbRef, courseID, accouncementID, userID, &modifier, full, version)
	case enums.CourseUserRoleGarant:
		if courseID == nil {
			return nil, &common.ErrorResponse{
				Code:    500,
				Message: "Missing courseId",
			}
		}
		modifier := func(db *gorm.DB) *gorm.DB {
			if filters != nil {
				db = (*filters)(db)
			}
			return db.Where("created_by_role = ?", userRole)
		}
		return r.accouncementRepo.GetAnnouncementByID(dbRef, courseID, accouncementID, userID, &modifier, full, version)
	case enums.CourseUserRoleTutor:
		if courseID == nil {
			return nil, &common.ErrorResponse{
				Code:    500,
				Message: "Missing courseId",
			}
		}
		modifier := func(db *gorm.DB) *gorm.DB {
			if filters != nil {
				db = (*filters)(db)
			}
			return db.Where("created_by_role = ?", userRole).Where("created_by_id = ?", userID)
		}
		return r.accouncementRepo.GetAnnouncementByID(dbRef, courseID, accouncementID, userID, &modifier, full, version)
	default:
		return nil, &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
			Details: "Code: 92",
		}
	}
}

func (r *announcementService) ListAnnouncements(
	dbRef *gorm.DB,
	courseID *uint,
	userID uint,
	userRole enums.CourseUserRoleEnum,
	filters *(func(*gorm.DB) *gorm.DB),
	full bool,
	searchParams *common.SearchRequest,
	onlyActive bool,
) ([]*models.Announcement, int64, *common.ErrorResponse) {
	switch userRole {
	case enums.CourseUserRoleAdmin:
		modifier := func(db *gorm.DB) *gorm.DB {
			if filters != nil {
				db = (*filters)(db)
			}
			return db.Where("created_by_role = ?", userRole)
		}
		return r.accouncementRepo.ListAnnouncements(dbRef, courseID, userID, &modifier, full, searchParams, onlyActive)
	case enums.CourseUserRoleGarant:
		if courseID == nil {
			return nil, 0, &common.ErrorResponse{
				Code:    500,
				Message: "Missing courseId",
			}
		}
		modifier := func(db *gorm.DB) *gorm.DB {
			if filters != nil {
				db = (*filters)(db)
			}
			return db.Where("created_by_role = ?", userRole)
		}
		return r.accouncementRepo.ListAnnouncements(dbRef, courseID, userID, &modifier, full, searchParams, onlyActive)
	case enums.CourseUserRoleTutor:
		if courseID == nil {
			return nil, 0, &common.ErrorResponse{
				Code:    500,
				Message: "Missing courseId",
			}
		}
		modifier := func(db *gorm.DB) *gorm.DB {
			if filters != nil {
				db = (*filters)(db)
			}
			return db.Where("created_by_role = ?", userRole).Where("created_by_id = ?", userID)
		}
		return r.accouncementRepo.ListAnnouncements(dbRef, courseID, userID, &modifier, full, searchParams, onlyActive)
	default:
		return nil, 0, &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
			Details: "Code: 93",
		}
	}
}
