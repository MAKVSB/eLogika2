package services

import (
	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/categories/dtos"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/repositories"
	"gorm.io/gorm"
)

type CategoryServiceI interface {
	CheckStepNotUsed(
		dbRef *gorm.DB,
		stepId uint,
	) *common.ErrorResponse
	SyncSteps(
		dbRef *gorm.DB,
		category *models.Category,
		newSteps []dtos.StepDTO,
	) (uint, *common.ErrorResponse)
}

type categoryService struct {
	categoryRepo repositories.CategoryRepositoryI
}

func NewCategoryService(categoryRepo repositories.CategoryRepositoryI) CategoryServiceI {
	return &categoryService{categoryRepo}
}

func (r *categoryService) CheckStepNotUsed(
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

func (r *categoryService) SyncSteps(
	dbRef *gorm.DB,
	category *models.Category,
	newSteps []dtos.StepDTO,
) (uint, *common.ErrorResponse) {
	return r.categoryRepo.SyncSteps(dbRef, category, newSteps)
}
