package dtos

import (
	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common/enums"
)

type CourseItemDTO struct {
	ID      uint `json:"id"`
	Version uint `json:"version"`

	Name              string                      `json:"name"`
	Type              enums.CourseItemTypeEnum    `json:"type"`
	PointsMin         uint                        `json:"pointsMin"`
	PointsMax         uint                        `json:"pointsMax"`
	Mandatory         bool                        `json:"mandatory"`
	StudyForm         enums.StudyFormEnum         `json:"studyForm"`
	MaxAttempts       uint                        `json:"maxAttempts"`
	AllowNegative     bool                        `json:"allowNegative"`
	CreatedByRole     enums.CourseUserRoleEnum    `json:"createdByRole"`
	ManagedBy         enums.CourseUserRoleEnum    `json:"managedBy"`
	EvaluateByAttempt enums.EvaluateByAttemptEnum `json:"evaluateByAttempt"`
	IncludeInResults  bool                        `json:"includeInResults"`

	ActivityDetail *CourseItemActivityDTO `json:"activityDetail,omitempty"`
	TestDetail     *CourseItemTestDTO     `json:"testDetail,omitempty"`
	GroupDetail    *CourseItemGroupDTO    `json:"groupDetail,omitempty"`
	Children       []*CourseItemDTO       `json:"children"`
	FilesToken     string                 `json:"filesToken"`

	// Permissions
	IsEditable  bool `json:"isEditable"`
	IsManagable bool `json:"isManagable"`
}

func (m CourseItemDTO) From(d *models.CourseItem, filesToken string) CourseItemDTO {
	if !d.IsViewable {
		panic("Item cannot be viewed")
	}
	dto := CourseItemDTO{
		ID:      d.ID,
		Version: d.Version,

		Name:              d.Name,
		Type:              d.Type,
		PointsMin:         d.PointsMin,
		PointsMax:         d.PointsMax,
		Mandatory:         d.Mandatory,
		StudyForm:         d.StudyForm,
		MaxAttempts:       d.MaxAttempts,
		AllowNegative:     d.AllowNegative,
		CreatedByRole:     d.CreatedByRole,
		ManagedBy:         d.ManagedBy,
		EvaluateByAttempt: d.EvaluateByAttempt,
		IncludeInResults:  d.IncludeInResults,
		Children:          make([]*CourseItemDTO, len(d.Children)),
		FilesToken:        filesToken,

		IsEditable:  d.IsEditable,
		IsManagable: d.IsManagable,
	}

	for v_i, v := range d.Children {
		a := CourseItemDTO{}.From(v, "")
		dto.Children[v_i] = &a
	}

	if d.ActivityDetail != nil {
		a := CourseItemActivityDTO{}.From(d.ActivityDetail)
		dto.ActivityDetail = &a
	}

	if d.TestDetail != nil {
		a := CourseItemTestDTO{}.From(d.TestDetail)
		dto.TestDetail = &a
	}

	if d.GroupDetail != nil {
		a := CourseItemGroupDTO{}.From(d.GroupDetail)
		dto.GroupDetail = &a
	}

	return dto
}
