package dtos

import (
	"time"

	"elogika.vsb.cz/backend/models"
)

type JoinedStudentDTO struct {
	ID           uint       `json:"id"`
	UserID       uint       `json:"userId"`
	DegreeBefore string     `json:"degreeBefore"`
	FirstName    string     `json:"firstName"`
	FamilyName   string     `json:"familyName"`
	DegreeAfter  string     `json:"degreeAfter"`
	Username     string     `json:"username"`
	Email        string     `json:"email"`
	CreatedAt    time.Time  `json:"createdAt"`
	DeletedAt    *time.Time `json:"deletedAt"`

	Results []JoinedStudentResultDTO `json:"results"`
	Points  float64                  `json:"points"`
	Passed  bool                     `json:"passed"`
}

func (m JoinedStudentDTO) From(d *models.UserTerm, points float64, passed bool) JoinedStudentDTO {
	dto := JoinedStudentDTO{
		ID:           d.ID,
		UserID:       d.User.ID,
		DegreeBefore: d.User.DegreeBefore,
		FirstName:    d.User.FirstName,
		FamilyName:   d.User.FamilyName,
		DegreeAfter:  d.User.DegreeAfter,
		Username:     d.User.Username,
		Email:        d.User.Email,
		CreatedAt:    d.CreatedAt,

		Results: make([]JoinedStudentResultDTO, len(d.Results)),
		Points:  points,
		Passed:  passed,
	}

	if d.DeletedAt.Valid {
		dto.DeletedAt = &d.DeletedAt.Time
	}

	for i, v := range d.Results {
		dto.Results[i] = JoinedStudentResultDTO{}.From(v)
	}

	return dto
}
