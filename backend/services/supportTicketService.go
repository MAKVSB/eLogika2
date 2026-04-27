package services

import (
	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/repositories"
	"gorm.io/gorm"
)

type SupportTicketServiceI interface {
	GetSupportTicketByID(
		dbRef *gorm.DB,
		ticketID uint,
		userID uint,
		isAdmin bool,
		filters *(func(*gorm.DB) *gorm.DB),
		full bool,
	) (*models.SupportTicket, *common.ErrorResponse)
	ListSupportTickets(
		dbRef *gorm.DB,
		userID uint,
		isAdmin bool,
		filters *(func(*gorm.DB) *gorm.DB),
		full bool,
		searchParams *common.SearchRequest,
	) ([]*models.SupportTicket, int64, *common.ErrorResponse)
}

type supportTicketService struct {
	supportTicketRepo repositories.SupportTicketRepositoryI
}

func NewSupportTicketService(supportTicketRepo repositories.SupportTicketRepositoryI) SupportTicketServiceI {
	return &supportTicketService{supportTicketRepo}
}

func (r *supportTicketService) GetSupportTicketByID(
	dbRef *gorm.DB,
	ticketID uint,
	userID uint,
	isAdmin bool,
	filters *(func(*gorm.DB) *gorm.DB),
	full bool,
) (*models.SupportTicket, *common.ErrorResponse) {
	if isAdmin {
		return r.supportTicketRepo.GetSupportTicketByID(dbRef, ticketID, filters, full)
	} else {
		modifier := func(db *gorm.DB) *gorm.DB {
			if filters != nil {
				db = (*filters)(db)
			}
			return db.Where("created_by_id = ?", userID)
		}
		return r.supportTicketRepo.GetSupportTicketByID(dbRef, ticketID, &modifier, full)
	}
}

func (r *supportTicketService) ListSupportTickets(
	dbRef *gorm.DB,
	userID uint,
	isAdmin bool,
	filters *(func(*gorm.DB) *gorm.DB),
	full bool,
	searchParams *common.SearchRequest,
) ([]*models.SupportTicket, int64, *common.ErrorResponse) {
	if isAdmin {
		return r.supportTicketRepo.ListSupportTickets(dbRef, filters, full, searchParams)
	} else {
		modifier := func(db *gorm.DB) *gorm.DB {
			if filters != nil {
				db = (*filters)(db)
			}
			return db.Where("created_by_id = ?", userID)
		}
		return r.supportTicketRepo.ListSupportTickets(dbRef, &modifier, full, searchParams)
	}
}
