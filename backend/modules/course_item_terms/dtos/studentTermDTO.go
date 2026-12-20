package dtos

import (
	"strings"
	"time"

	"elogika.vsb.cz/backend/models"
	services_course_item "elogika.vsb.cz/backend/services/courseItem"
)

type StudentTermDTO struct {
	ID                  uint      `json:"id"`
	Version             uint      `json:"version"`
	CourseID            uint      `json:"courseId"`
	CourseItemID        uint      `json:"courseItemId"`
	CourseItemName      string    `json:"courseItemName"`
	CourseItemGroupName string    `json:"courseItemGroupName"`
	RootItemID          uint      `json:"rootItemId"`
	RootItemName        string    `json:"rootItemName"`
	Name                string    `json:"name"`
	ActiveFrom          time.Time `json:"activeFrom"`
	ActiveTo            time.Time `json:"activeTo"`
	RequiresSign        bool      `json:"requiresSign"`
	SignInFrom          time.Time `json:"signInFrom"`
	SignInTo            time.Time `json:"signInTo"`
	SignOutFrom         time.Time `json:"signOutFrom"`
	SignOutTo           time.Time `json:"signOutTo"`
	// OfflineTo:    n,
	Classroom   string `json:"classroom"`
	StudentsMax uint   `json:"studentsMax"`
	Tries       uint   `json:"tries"`

	StudentsJoined int    `json:"studentsJoined"`
	CanJoin        bool   `json:"canJoin"`
	CanJoinErr     string `json:"canJoinErr"`
	CanLeave       bool   `json:"canLeave"`
	CanLeaveErr    string `json:"canLeaveErr"`
	Joined         bool   `json:"joined"`
}

func (m StudentTermDTO) From(
	d *models.Term,
	freeSpaces int,
	joined bool,
	canJoin bool,
	canJoinErr error,
	canLeave bool,
	canLeaveErr error,
	hierarchy *services_course_item.Hierarchy,
) StudentTermDTO {
	ancestors := ancestorsOf(d, hierarchy)

	dto := StudentTermDTO{
		ID:      d.ID,
		Version: d.Version,

		CourseID:            d.CourseID,
		CourseItemID:        d.CourseItemID,
		CourseItemName:      d.CourseItem.Name,
		CourseItemGroupName: groupName(ancestors),
		Name:                d.Name,
		ActiveFrom:          d.ActiveFrom,
		ActiveTo:            d.ActiveTo,
		RequiresSign:        d.RequiresSign,
		SignInFrom:          d.SignInFrom,
		SignInTo:            d.SignInTo,
		SignOutFrom:         d.SignOutFrom,
		SignOutTo:           d.SignOutTo,
		// OfflineTo:    d.OfflineTo,
		Classroom:   d.Classroom,
		StudentsMax: d.StudentsMax,
		Tries:       d.Tries,

		StudentsJoined: int(d.StudentsMax) - freeSpaces,
		CanJoin:        canJoin,
		CanLeave:       canLeave,
		Joined:         joined,
	}

	if len(ancestors) > 0 {
		dto.RootItemID = ancestors[0].ID
		dto.RootItemName = ancestors[0].Name
	} else {
		dto.RootItemID = d.CourseItemID
		dto.RootItemName = d.CourseItem.Name
	}

	if canJoinErr != nil {
		dto.CanJoinErr = canJoinErr.Error()
	}
	if canLeaveErr != nil {
		dto.CanLeaveErr = canLeaveErr.Error()
	}

	return dto
}

func ancestorsOf(t *models.Term, hierarchy *services_course_item.Hierarchy) []services_course_item.HierarchyNode {
	if ancestors, ok := hierarchy.Ancestors(t.CourseItemID); ok {
		return ancestors
	}

	var ancestors []services_course_item.HierarchyNode
	if t.CourseItem != nil {
		for p := t.CourseItem.Parent; p != nil; p = p.Parent {
			ancestors = append([]services_course_item.HierarchyNode{{ID: p.ID, Name: p.Name}}, ancestors...)
		}
	}
	return ancestors
}

func groupName(ancestors []services_course_item.HierarchyNode) string {
	names := make([]string, len(ancestors))
	for i, a := range ancestors {
		names[i] = a.Name
	}
	return strings.Join(names, "→")
}
