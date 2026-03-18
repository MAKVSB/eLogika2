package services

import (
	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/categories/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/repositories"
	"gorm.io/gorm"
)

type CategoryService struct {
	categoryRepo *repositories.CategoryRepository
}

func NewCategoryService(repo *repositories.CategoryRepository) *CategoryService {
	return &CategoryService{categoryRepo: repo}
}

func (r *CategoryService) CheckStepNotUsed(
	dbRef *gorm.DB,
	stepId uint,
) *common.ErrorResponse {
	isUsed, err := r.categoryRepo.IsStepUsed(dbRef, stepId)
	if err != nil {
		return err
	}
	if isUsed {
		return &common.ErrorResponse{
			Code:    0,
			Message: "Step is used in question",
		}
	}

	return nil
}

func (r *CategoryService) SyncSteps(
	dbRef *gorm.DB,
	category *models.Category,
	newSteps []dtos.StepDTO,
) *common.ErrorResponse {
	return r.categoryRepo.SyncSteps(dbRef, category, newSteps)
}
