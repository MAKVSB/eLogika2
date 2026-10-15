package services

import (
	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/repositories"
	"gorm.io/gorm"
)

type ChapterServiceI interface {
	GetChapterByID(
		dbRef *gorm.DB,
		courseID uint,
		chapterID uint,
		userRole enums.CourseUserRoleEnum,
		filters *(func(*gorm.DB) *gorm.DB),
		full bool,
		version *uint,
	) (*models.Chapter, *common.ErrorResponse)
	ListChapters(
		dbRef *gorm.DB,
		courseID uint,
		userID uint,
		userRole enums.CourseUserRoleEnum,
		filters *(func(*gorm.DB) *gorm.DB),
		full bool,
		searchParams *common.SearchRequest,
	) ([]*models.Chapter, int64, *common.ErrorResponse)
	GetNextInOrder(
		dbRef *gorm.DB,
		courseId uint,
		parentId uint,
		direction enums.MoveDirectionEnum,
		originalOrder uint,
	) (*models.Chapter, *common.ErrorResponse)
	ListChildChapters(
		dbRef *gorm.DB,
		parentId *uint,
	) ([]*models.Chapter, *common.ErrorResponse)
}

type chapterService struct {
	chapterRepo repositories.ChapterRepositoryI
}

func NewChapterService(chapterRepo repositories.ChapterRepositoryI) ChapterServiceI {
	return &chapterService{chapterRepo}
}

func (r *chapterService) GetChapterByID(
	dbRef *gorm.DB,
	courseID uint,
	chapterID uint,
	userRole enums.CourseUserRoleEnum,
	filters *(func(*gorm.DB) *gorm.DB),
	full bool,
	version *uint,
) (*models.Chapter, *common.ErrorResponse) {
	switch userRole {
	case enums.CourseUserRoleAdmin, enums.CourseUserRoleGarant, enums.CourseUserRoleTutor:
		return r.chapterRepo.GetChapterByID(dbRef, courseID, chapterID, filters, full, version, false)
	case enums.CourseUserRoleStudent:
		return r.chapterRepo.GetChapterByID(dbRef, courseID, chapterID, filters, full, version, true)
	default:
		return nil, &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
			Details: "Code: 97",
		}
	}
}

func (r *chapterService) ListChapters(
	dbRef *gorm.DB,
	courseID uint,
	userID uint,
	userRole enums.CourseUserRoleEnum,
	filters *(func(*gorm.DB) *gorm.DB),
	full bool,
	searchParams *common.SearchRequest,
) ([]*models.Chapter, int64, *common.ErrorResponse) {
	switch userRole {
	case enums.CourseUserRoleAdmin, enums.CourseUserRoleGarant, enums.CourseUserRoleTutor:
		return r.chapterRepo.ListChapters(dbRef, courseID, filters, full, searchParams, false)
	case enums.CourseUserRoleStudent:
		return r.chapterRepo.ListChapters(dbRef, courseID, filters, full, searchParams, true)
	default:
		return nil, 0, &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
			Details: "Code: 98",
		}
	}
}

func (r *chapterService) GetNextInOrder(
	dbRef *gorm.DB,
	courseId uint,
	parentId uint,
	direction enums.MoveDirectionEnum,
	originalOrder uint,
) (*models.Chapter, *common.ErrorResponse) {
	return r.chapterRepo.GetNextInOrder(dbRef, courseId, parentId, direction, originalOrder)
}

func (r *chapterService) ListChildChapters(
	dbRef *gorm.DB,
	parentId *uint,
) ([]*models.Chapter, *common.ErrorResponse) {
	if parentId == nil {
		return nil, nil
	}
	return r.chapterRepo.ListChildChapters(dbRef, *parentId)
}
