package models

import (
	"time"

	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"gorm.io/gorm"
)

type CourseItem struct {
	CommonModel
	ID            uint                     `gorm:"primarykey"`
	CreatedAt     time.Time                ``
	CreatedById   uint                     ``
	CreatedByRole enums.CourseUserRoleEnum ``
	CreatedBy     *User                    ``
	UpdatedAt     time.Time                `gorm:"autoUpdateTime"`
	DeletedAt     gorm.DeletedAt           ``
	Version       uint                     ``

	Name              string                      ``
	Type              enums.CourseItemTypeEnum    ``
	PointsMin         uint                        ``
	PointsMax         uint                        ``
	Mandatory         bool                        ``
	StudyForm         enums.StudyFormEnum         ``
	MaxAttempts       uint                        ``
	AllowNegative     bool                        ``
	ManagedBy         enums.CourseUserRoleEnum    ``
	EvaluateByAttempt enums.EvaluateByAttemptEnum ``
	IncludeInResults  bool                        ``

	ActivityDetailID *uint ``
	TestDetailID     *uint ``
	GroupDetailID    *uint ``
	ParentID         *uint ``
	CourseID         uint  ``

	ActivityDetail *CourseItemActivity ``
	TestDetail     *CourseItemTest     ``
	GroupDetail    *CourseItemGroup    ``
	Children       []*CourseItem       `gorm:"foreignKey:ParentID"`
	Terms          []*Term             ``
	Parent         *CourseItem         ``

	// Temp values for querying
	IsViewable  bool `gorm:"-"`
	IsManagable bool `gorm:"-"`
	IsEditable  bool `gorm:"-"`
	Results     []*CourseItemResult
}

func (item *CourseItem) AssignCoursePermissions(
	userID uint,
	userRole enums.CourseUserRoleEnum,
) {
	switch userRole {
	case enums.CourseUserRoleAdmin:
		item.IsViewable = true
		item.IsManagable = true
		item.IsEditable = true
	case enums.CourseUserRoleGarant:
		item.IsViewable = item.CreatedByRole == enums.CourseUserRoleGarant
		item.IsManagable = item.IsViewable
		item.IsEditable = item.IsViewable
	case enums.CourseUserRoleTutor:
		item.IsViewable = item.CreatedByRole == enums.CourseUserRoleGarant || item.CreatedById == userID
		if item.CreatedByRole == enums.CourseUserRoleGarant {
			item.IsManagable = item.ManagedBy == enums.CourseUserRoleTutor
		} else {
			item.IsManagable = item.CreatedById == userID
		}
		item.IsEditable = false
	default:
		item.IsViewable = false
		item.IsManagable = false
		item.IsEditable = false
	}

	if item.Children != nil {
		for _, c := range item.Children {
			c.AssignCoursePermissions(userID, userRole)
		}
	}
}

func (CourseItem) TableName() string {
	return "course_items"
}

func (CourseItem) ApplyFilters(query *gorm.DB, filters []common.SearchRequestFilter, model any, extra map[string]interface{}) (*gorm.DB, *common.ErrorResponse) {
	if filters != nil {
		// 1) Handle special cases and build a new slice without them
		var remainingFilters []common.SearchRequestFilter
		for _, filter := range filters {
			if filter.ID == "ParentID" {
				if filter.Value == "NULL" {
					query = query.Where("parent_id IS NULL")
				} else {
					query = query.Where("parent_id = ?", filter.Value)
				}
			} else {
				remainingFilters = append(remainingFilters, filter)
			}
		}

		query, err := CommonModel{}.ApplyFilters(query, remainingFilters, CourseItem{}, nil, "")
		if err != nil {
			return query, err
		}
	}
	return query, nil
}
