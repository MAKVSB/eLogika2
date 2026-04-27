package repositories

import (
	"strconv"

	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/templates/dtos"
	"gorm.io/gorm"
)

type TemplateRepositoryI interface {
	GetTemplateByID(
		dbRef *gorm.DB,
		courseID uint,
		templateID uint,
		filters *(func(*gorm.DB) *gorm.DB),
		full bool,
		version *uint,
	) (*models.Template, *common.ErrorResponse)
	ListTemplates(
		dbRef *gorm.DB,
		courseID uint,
		filters *(func(*gorm.DB) *gorm.DB),
		full bool,
		searchParams *common.SearchRequest,
	) ([]*models.Template, int64, *common.ErrorResponse)
	IsTemplateUsed(
		dbRef *gorm.DB,
		templateId uint,
	) (bool, *common.ErrorResponse)
	SyncSteps(
		dbRef *gorm.DB,
		segment *models.TemplateBlockSegment,
		newSteps []uint,
	) *common.ErrorResponse
	SyncQuestions(
		dbRef *gorm.DB,
		segment *models.TemplateBlockSegment,
		newQuestions []uint,
	) *common.ErrorResponse
	UpdateSegment(
		dbRef *gorm.DB,
		updateDTO dtos.TemplateBlockSegmentDTO,
		blockId uint,
	) (*models.TemplateBlockSegment, *common.ErrorResponse)
	UpdateSegments(
		dbRef *gorm.DB,
		block *models.TemplateBlock,
		updateDTOs []dtos.TemplateBlockSegmentDTO,
	) *common.ErrorResponse
	UpdateBlock(
		dbRef *gorm.DB,
		updateDTO dtos.TemplateBlockDTO,
		templateId uint,
	) (*models.TemplateBlock, *common.ErrorResponse)
	UpdateBlocks(
		dbRef *gorm.DB,
		template *models.Template,
		updateDTOs []dtos.TemplateBlockDTO,
	) *common.ErrorResponse
	DeleteSurplus(
		dbRef *gorm.DB,
		model interface{},
		modelName string,
		filter func(db *gorm.DB) *gorm.DB,
		retainItems []uint,
	) *common.ErrorResponse
}

type templateRepository struct{}

func NewTemplateRepository() TemplateRepositoryI {
	return &templateRepository{}
}

func (r *templateRepository) GetTemplateByID(
	dbRef *gorm.DB,
	courseID uint,
	templateID uint,
	filters *(func(*gorm.DB) *gorm.DB),
	full bool,
	version *uint,
) (*models.Template, *common.ErrorResponse) {
	query := dbRef.
		Where("course_id = ?", courseID).
		InnerJoins("CreatedBy")

	if filters != nil {
		query = (*filters)(query)
	}

	if full {
		query = query.
			Preload("Blocks").
			Preload("Blocks.Segments").
			Preload("Blocks.Segments.Questions").
			Preload("Blocks.Segments.Steps")
	}

	var template *models.Template
	if err := query.
		First(&template, templateID).Error; err != nil {
		return nil, &common.ErrorResponse{
			Code:    404,
			Message: "Failed to fetch template",
			Details: err.Error(),
		}
	}

	if version != nil {
		if template.Version != *version {
			return nil, &common.ErrorResponse{
				Code:    409,
				Message: "Version mismatched",
				Details: strconv.Itoa(int(*version)) + " " + strconv.Itoa(int(template.Version)),
			}
		}
	}

	return template, nil
}

func (r *templateRepository) ListTemplates(
	dbRef *gorm.DB,
	courseID uint,
	filters *(func(*gorm.DB) *gorm.DB),
	full bool,
	searchParams *common.SearchRequest,
) ([]*models.Template, int64, *common.ErrorResponse) {
	var err *common.ErrorResponse
	query := dbRef.
		Model(&models.Template{}).
		Where("course_id = ?", courseID).
		InnerJoins("CreatedBy").
		Preload("Blocks")

	if filters != nil {
		query = (*filters)(query)
	}

	if full {
		query = query.
			Preload("Blocks.Segments").
			Preload("Blocks.Segments.Questions").
			Preload("Blocks.Segments.Steps")
	}

	// Apply filters, sorting, pagination
	if searchParams != nil {
		query, err = models.Template{}.ApplyFilters(query, searchParams.ColumnFilters, models.Template{}, map[string]interface{}{}, "")
		if err != nil {
			return nil, 0, err
		}
		query = models.Template{}.ApplySorting(query, searchParams.Sorting, "id DESC")
	}
	totalCount := models.Template{}.GetCount(query) // Gets count before pagination
	if searchParams != nil {
		query = models.Template{}.ApplyPagination(query, searchParams.Pagination)
	}

	var templates []*models.Template
	if err := query.
		Find(&templates).Error; err != nil {
		return nil, 0, &common.ErrorResponse{
			Code:    404,
			Message: "Failed to fetch template",
			Details: err.Error(),
		}
	}

	return templates, totalCount, nil
}

func (r *templateRepository) IsTemplateUsed(
	dbRef *gorm.DB,
	templateId uint,
) (bool, *common.ErrorResponse) {
	// Check generated tests
	var usedCount int64
	if err := dbRef.
		Model(&models.CourseItemTest{}).
		Where("test_template_id = ?", templateId).
		Count(&usedCount).Error; err != nil {
		return false, &common.ErrorResponse{
			Code:    500,
			Message: "Failed to check if template is used",
			Details: err.Error(),
		}
	}

	return usedCount != 0, nil
}

func (r *templateRepository) SyncSteps(
	dbRef *gorm.DB,
	segment *models.TemplateBlockSegment,
	newSteps []uint,
) *common.ErrorResponse {
	q1 := dbRef.
		Model(&models.Step{}).
		Where("id IN ?", newSteps)

	if segment.CategoryID != nil {
		q1 = q1.Where("category_id = ?", segment.CategoryID)
	}

	if err := q1.
		Find(&segment.Steps).Error; err != nil {
		return &common.ErrorResponse{
			Code:    500,
			Message: "Failed to load steps",
			Details: err.Error(),
		}

	}
	if err := dbRef.
		Model(&segment).
		Association("Steps").
		Replace(&segment.Steps); err != nil {
		return &common.ErrorResponse{
			Code:    500,
			Message: "Failed to update steps",
		}
	}
	return nil
}

func (r *templateRepository) SyncQuestions(
	dbRef *gorm.DB,
	segment *models.TemplateBlockSegment,
	newQuestions []uint,
) *common.ErrorResponse {
	if err := dbRef.Model(&models.QuestionGroup{}).Where("id IN ?", newQuestions).Find(&segment.Questions).Error; err != nil {
		return &common.ErrorResponse{
			Code:    500,
			Message: "Failed to load questions",
		}
	}
	if err := dbRef.Model(&segment).Association("Questions").Replace(&segment.Questions); err != nil {
		return &common.ErrorResponse{
			Code:    500,
			Message: "Failed to update questions",
		}
	}

	return nil
}

func (r *templateRepository) UpdateSegment(
	dbRef *gorm.DB,
	updateDTO dtos.TemplateBlockSegmentDTO,
	blockId uint,
) (*models.TemplateBlockSegment, *common.ErrorResponse) {
	var segment *models.TemplateBlockSegment

	if updateDTO.ID != 0 {
		if err := dbRef.
			First(&segment, updateDTO.ID).Error; err != nil {
			return nil, &common.ErrorResponse{
				Code:    500,
				Message: "Failed to fetch template block segment data",
			}
		}
	} else {
		segment = &models.TemplateBlockSegment{
			ID:              0,
			TemplateBlockID: blockId,
			ChapterID:       updateDTO.ChapterID,
		}
	}

	segment.QuestionCount = updateDTO.QuestionCount
	segment.ChapterID = updateDTO.ChapterID
	segment.CategoryID = updateDTO.CategoryID
	segment.StepsMode = updateDTO.StepsMode
	segment.FilterBy = updateDTO.FilterBy

	if err := dbRef.Save(&segment).Error; err != nil {
		return nil, &common.ErrorResponse{
			Code:    500,
			Message: "Failed to update template segment",
		}
	}

	// Sync steps
	if err := r.SyncSteps(dbRef, segment, updateDTO.Steps); err != nil {
		return nil, err
	}

	// Sync questions
	if err := r.SyncQuestions(dbRef, segment, updateDTO.Questions); err != nil {
		return nil, err
	}
	return segment, nil
}

func (r *templateRepository) UpdateSegments(
	dbRef *gorm.DB,
	block *models.TemplateBlock,
	updateDTOs []dtos.TemplateBlockSegmentDTO,
) *common.ErrorResponse {
	block.Segments = make([]*models.TemplateBlockSegment, len(updateDTOs))

	retainIds := make([]uint, 0)
	for j, seg := range updateDTOs {
		segment, err := r.UpdateSegment(dbRef, seg, block.ID)
		if err != nil {
			return err
		}

		block.Segments[j] = segment
		retainIds = append(retainIds, segment.ID)
	}

	ds := func(db *gorm.DB) *gorm.DB {
		return db.Where("template_block_id = ?", block.ID)
	}
	if err := r.DeleteSurplus(dbRef, models.TemplateBlockSegment{}, "block", ds, retainIds); err != nil {
		return err
	}
	return nil
}

func (r *templateRepository) UpdateBlock(
	dbRef *gorm.DB,
	updateDTO dtos.TemplateBlockDTO,
	templateId uint,
) (*models.TemplateBlock, *common.ErrorResponse) {
	var block *models.TemplateBlock

	if updateDTO.ID != 0 {
		if err := dbRef.
			First(&block, updateDTO.ID).Error; err != nil {
			return nil, &common.ErrorResponse{
				Code:    500,
				Message: "Failed to fetch template block data",
			}
		}
	} else {
		block = &models.TemplateBlock{
			ID:         0,
			TemplateID: templateId,
		}
	}

	block.Title = updateDTO.Title
	block.ShowName = updateDTO.ShowName
	block.DifficultyFrom = updateDTO.DifficultyFrom
	block.DifficultyTo = updateDTO.DifficultyTo
	block.Weight = updateDTO.Weight
	block.QuestionFormat = updateDTO.QuestionFormat
	block.QuestionCount = updateDTO.QuestionCount
	block.AnswerCount = updateDTO.AnswerCount
	block.AnswerDistribution = updateDTO.AnswerDistribution
	block.WrongAnswerPercentage = updateDTO.WrongAnswerPercentage
	block.MixInsideBlock = updateDTO.MixInsideBlock
	block.AllowEmptyAnswers = updateDTO.AllowEmptyAnswers

	if err := dbRef.Save(&block).Error; err != nil {
		return nil, &common.ErrorResponse{
			Code:    500,
			Message: "Failed to update template block",
		}
	}

	if err := r.UpdateSegments(dbRef, block, updateDTO.Segments); err != nil {
		return nil, err
	}

	return block, nil
}

func (r *templateRepository) UpdateBlocks(
	dbRef *gorm.DB,
	template *models.Template,
	updateDTOs []dtos.TemplateBlockDTO,
) *common.ErrorResponse {
	template.Blocks = make([]*models.TemplateBlock, len(updateDTOs))

	retainIds := make([]uint, 0)
	for i, b := range updateDTOs {
		block, err := r.UpdateBlock(dbRef, b, template.ID)
		if err != nil {
			return err
		}

		template.Blocks[i] = block
		retainIds = append(retainIds, template.Blocks[i].ID)
	}
	ds := func(db *gorm.DB) *gorm.DB {
		return db.Where("template_id = ?", template.ID)
	}
	if err := r.DeleteSurplus(dbRef, models.TemplateBlock{}, "block", ds, retainIds); err != nil {
		return err
	}
	return nil
}

func (r *templateRepository) DeleteSurplus(
	dbRef *gorm.DB,
	model interface{},
	modelName string,
	filter func(db *gorm.DB) *gorm.DB,
	retainItems []uint,
) *common.ErrorResponse {
	var itemsToDelete []uint
	query := dbRef.Model(model)

	if filter != nil {
		query = filter(query)
	}

	if len(retainItems) != 0 {
		query = query.Where("id NOT IN (?)", retainItems)
	}

	if err := query.Pluck("id", &itemsToDelete).Error; err != nil {
		return &common.ErrorResponse{
			Code:    500,
			Message: "Failed to fetch " + modelName + "s to delete data",
			Details: err.Error(),
		}
	}

	for _, id := range itemsToDelete {
		if err := dbRef.
			Delete(&model, id).Error; err != nil {
			return &common.ErrorResponse{
				Code:    500,
				Message: "Failed to delete " + modelName,
			}
		}
	}
	return nil
}
