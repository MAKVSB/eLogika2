package repositories

import (
	"strconv"

	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common"
	"gorm.io/gorm"
)

type AnnouncementRepository struct{}

func NewAnnouncementRepository() *AnnouncementRepository {
	return &AnnouncementRepository{}
}

func (r *AnnouncementRepository) GetAnnouncementByID(
	dbRef *gorm.DB,
	courseID *uint,
	announcementID uint,
	userID uint,
	filters *(func(*gorm.DB) *gorm.DB),
	full bool,
	version *uint,
) (*models.Announcement, *common.ErrorResponse) {
	query := dbRef

	if courseID != nil {
		query = query.Where("course_id = ?", courseID)
	}

	if filters != nil {
		query = (*filters)(query)
	}
	var announcement *models.Announcement
	if err := query.
		First(&announcement, announcementID).Error; err != nil {
		return nil, &common.ErrorResponse{
			Code:    404,
			Message: "Failed to fetch announcement",
			Details: err.Error(),
		}
	}

	if version != nil {
		if announcement.Version != *version {
			return nil, &common.ErrorResponse{
				Code:    409,
				Message: "Version mismatched",
				Details: strconv.Itoa(int(*version)) + " " + strconv.Itoa(int(announcement.Version)),
			}
		}
	}

	return announcement, nil
}

func (r *AnnouncementRepository) ListAnnouncements(
	dbRef *gorm.DB,
	courseID *uint,
	userID uint,
	filters *(func(*gorm.DB) *gorm.DB),
	full bool,
	searchParams *common.SearchRequest,
) ([]*models.Announcement, int64, *common.ErrorResponse) {
	var err *common.ErrorResponse
	query := dbRef.Model(&models.Announcement{}).Preload("CreatedBy").Preload("UpdatedBy")

	if courseID != nil {
		query = query.Where("course_id = ?", courseID)
	}

	if filters != nil {
		query = (*filters)(query)
	}

	// Apply filters, sorting, pagination
	if searchParams != nil {
		query, err = models.Announcement{}.ApplyFilters(query, searchParams.ColumnFilters, models.Announcement{}, map[string]interface{}{}, "")
		if err != nil {
			return nil, 0, err
		}
		query = models.Announcement{}.ApplySorting(query, searchParams.Sorting, "id DESC")
	}
	totalCount := models.Announcement{}.GetCount(query) // Gets count before pagination
	if searchParams != nil {
		query = models.Announcement{}.ApplyPagination(query, searchParams.Pagination)
	}

	var announcements []*models.Announcement
	if err := query.
		Find(&announcements).Error; err != nil {
		return nil, 0, &common.ErrorResponse{
			Code:    404,
			Message: "Failed to fetch announcements",
			Details: err.Error(),
		}
	}

	return announcements, totalCount, nil
}
