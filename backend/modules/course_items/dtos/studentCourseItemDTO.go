package dtos

import (
	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common/enums"
	services_course_item "elogika.vsb.cz/backend/services/courseItem"
)

type StudentCourseItemDTO struct {
	ID               uint                     `json:"id"`
	Name             string                   `json:"name"`
	Type             enums.CourseItemTypeEnum `json:"type"`
	PointsMin        uint                     `json:"pointsMin"`
	PointsMax        uint                     `json:"pointsMax"`
	Mandatory        bool                     `json:"mandatory"`
	MaxAttempts      uint                     `json:"maxAttempts"`
	IncludeInResults bool                     `json:"includeInResults"`

	Childs  []StudentCourseItemDTO `json:"childs"`  // Needs to be assigned outside
	Results []*CourseItemResultDTO `json:"results"` // Needs to be assigned outside
	Points  float64                `json:"points"`  // Needs to be assigned outside
	Passed  bool                   `json:"passed"`  // Needs to be assigned outside
}

func (m StudentCourseItemDTO) From(d *models.CourseItem) StudentCourseItemDTO {
	if !d.IsViewable {
		panic("Item cannot be viewed")
	}
	dto := StudentCourseItemDTO{
		ID:               d.ID,
		Name:             d.Name,
		Type:             d.Type,
		PointsMin:        d.PointsMin,
		PointsMax:        d.PointsMax,
		Mandatory:        d.Mandatory,
		MaxAttempts:      d.MaxAttempts,
		IncludeInResults: d.IncludeInResults,
	}

	return dto
}

func (m StudentCourseItemDTO) From2(d *services_course_item.CourseItemResult) StudentCourseItemDTO {
	dto := StudentCourseItemDTO{
		ID:               d.CourseItem.ID,
		Name:             d.CourseItem.Name,
		Type:             d.CourseItem.Type,
		PointsMin:        d.CourseItem.PointsMin,
		PointsMax:        d.CourseItem.PointsMax,
		Mandatory:        d.CourseItem.Mandatory,
		MaxAttempts:      d.CourseItem.MaxAttempts,
		IncludeInResults: d.CourseItem.IncludeInResults,

		Childs: make([]StudentCourseItemDTO, len(d.Children)),
		// Results
		Points: d.Points,
		Passed: d.RequirementsMet,
	}

	for i, child := range d.Children {
		dto.Childs[i] = StudentCourseItemDTO{}.From2(child)
	}

	return dto
}
