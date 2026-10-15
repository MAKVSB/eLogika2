package services

import (
	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"elogika.vsb.cz/backend/modules/templates/dtos"
	"elogika.vsb.cz/backend/repositories"
	"gorm.io/gorm"
)

type TemplateServiceI interface {
	GetTemplateByID(
		dbRef *gorm.DB,
		courseID uint,
		templateID uint,
		userID uint,
		userRole enums.CourseUserRoleEnum,
		filters *(func(*gorm.DB) *gorm.DB),
		full bool,
		version *uint,
	) (*models.Template, *common.ErrorResponse)
	ListTemplates(
		dbRef *gorm.DB,
		courseID uint,
		userID uint,
		userRole enums.CourseUserRoleEnum,
		filters *(func(*gorm.DB) *gorm.DB),
		full bool,
		searchParams *common.SearchRequest,
	) ([]*models.Template, int64, *common.ErrorResponse)
	CheckNotUsed(
		dbRef *gorm.DB,
		templateId uint,
	) *common.ErrorResponse
	UpdateBlocks(
		dbRef *gorm.DB,
		template *models.Template,
		updateDTOs []dtos.TemplateBlockDTO,
	) *common.ErrorResponse
	CheckBlockWeightsAndCount(
		blockData []dtos.TemplateBlockDTO,
	) *common.ErrorResponse
}

type templateService struct {
	templateRepo repositories.TemplateRepositoryI
}

func NewTemplateService(templateRepo repositories.TemplateRepositoryI) TemplateServiceI {
	return &templateService{templateRepo}
}

func (r *templateService) GetTemplateByID(
	dbRef *gorm.DB,
	courseID uint,
	templateID uint,
	userID uint,
	userRole enums.CourseUserRoleEnum,
	filters *(func(*gorm.DB) *gorm.DB),
	full bool,
	version *uint,
) (*models.Template, *common.ErrorResponse) {
	switch userRole {
	case enums.CourseUserRoleAdmin:
		return r.templateRepo.GetTemplateByID(dbRef, courseID, templateID, filters, full, version)
	case enums.CourseUserRoleGarant:
		modifier := func(db *gorm.DB) *gorm.DB {
			if filters != nil {
				db = (*filters)(db)
			}
			return db.Where("managed_by = ?", enums.CourseUserRoleGarant)
		}
		return r.templateRepo.GetTemplateByID(dbRef, courseID, templateID, &modifier, full, version)
	case enums.CourseUserRoleTutor:
		modifier := func(db *gorm.DB) *gorm.DB {
			if filters != nil {
				db = (*filters)(db)
			}
			return db.Where("managed_by = ? AND created_by_id = ?", enums.CourseUserRoleTutor, userID)
		}
		return r.templateRepo.GetTemplateByID(dbRef, courseID, templateID, &modifier, full, version)
	default:
		return nil, &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
			Details: "Code: 105",
		}
	}
}

func (r *templateService) ListTemplates(
	dbRef *gorm.DB,
	courseID uint,
	userID uint,
	userRole enums.CourseUserRoleEnum,
	filters *(func(*gorm.DB) *gorm.DB),
	full bool,
	searchParams *common.SearchRequest,
) ([]*models.Template, int64, *common.ErrorResponse) {
	switch userRole {
	case enums.CourseUserRoleAdmin:
		return r.templateRepo.ListTemplates(dbRef, courseID, filters, full, searchParams)
	case enums.CourseUserRoleGarant:
		modifier := func(db *gorm.DB) *gorm.DB {
			if filters != nil {
				db = (*filters)(db)
			}
			return db.Where("managed_by = ?", enums.CourseUserRoleGarant)
		}
		return r.templateRepo.ListTemplates(dbRef, courseID, &modifier, full, searchParams)
	case enums.CourseUserRoleTutor:
		modifier := func(db *gorm.DB) *gorm.DB {
			if filters != nil {
				db = (*filters)(db)
			}
			return db.Where("managed_by = ? AND created_by_id = ?", enums.CourseUserRoleTutor, userID)
		}
		return r.templateRepo.ListTemplates(dbRef, courseID, &modifier, full, searchParams)
	default:
		return nil, 0, &common.ErrorResponse{
			Code:    403,
			Message: "Not enough permissions",
			Details: "Code: 106",
		}
	}
}

func (r *templateService) CheckNotUsed(
	dbRef *gorm.DB,
	templateId uint,
) *common.ErrorResponse {
	isUsed, err := r.templateRepo.IsTemplateUsed(dbRef, templateId)
	if err != nil {
		return err
	}
	if isUsed {
		return &common.ErrorResponse{
			Code:    500,
			Message: "Template is used by other resources",
			// TODO Resources
		}
	}

	return nil
}

func (r *templateService) UpdateBlocks(
	dbRef *gorm.DB,
	template *models.Template,
	updateDTOs []dtos.TemplateBlockDTO,
) *common.ErrorResponse {
	return r.templateRepo.UpdateBlocks(dbRef, template, updateDTOs)
}

func (r *templateService) CheckBlockWeightsAndCount(
	blockData []dtos.TemplateBlockDTO,
) *common.ErrorResponse {
	// Check question counts and block sums are valid
	blockWeight := 0
	for _, block := range blockData {
		blockWeight += int(block.Weight)

		segmentQuestionsSum := uint(0)
		for _, segment := range block.Segments {
			segmentQuestionsSum += segment.QuestionCount
		}
		if segmentQuestionsSum != block.QuestionCount {
			return &common.ErrorResponse{
				Code:    422,
				Message: "Question counts are not consistent",
			}
		}
	}
	if blockWeight != 100 {
		return &common.ErrorResponse{
			Code:    422,
			Message: "Block weights must sum to 100%",
		}
	}
	return nil
}
