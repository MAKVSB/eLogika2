package dtos

import (
	"time"

	"elogika.vsb.cz/backend/models"
)

type AutoBonusAsssignmentDTO struct {
	StudentID    uint                        `json:"studentId"`
	Student      AutoBonusAssignmentUserDTO  `json:"student"`
	AssignedByID *uint                       `json:"assignedById"`
	AssignedBy   *AutoBonusAssignmentUserDTO `json:"assignedBy"`
	AssignedAt   *time.Time                  `json:"assignedAt"`
	Points       float64                     `json:"points"`
}

func (m AutoBonusAsssignmentDTO) From(d *models.User) AutoBonusAsssignmentDTO {
	if d.AutoBonusAssignment != nil && d.AutoBonusAssignment.ID != 0 {
		assignedByID := AutoBonusAssignmentUserDTO{}.From(d.AutoBonusAssignment.AssignedBy)
		return AutoBonusAsssignmentDTO{
			StudentID:    d.AutoBonusAssignment.StudentID,
			Student:      AutoBonusAssignmentUserDTO{}.From(d),
			AssignedByID: &d.AutoBonusAssignment.AssignedByID,
			AssignedBy:   &assignedByID,
			AssignedAt:   &d.AutoBonusAssignment.AssignedAt,
			Points:       d.AutoBonusAssignment.Points,
		}
	} else {
		return AutoBonusAsssignmentDTO{
			StudentID:    d.ID,
			Student:      AutoBonusAssignmentUserDTO{}.From(d),
			AssignedByID: nil,
			AssignedBy:   nil,
			AssignedAt:   nil,
			Points:       0,
		}
	}

}
