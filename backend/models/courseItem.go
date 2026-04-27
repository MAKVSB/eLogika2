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
	CreatedAt     time.Time                `gorm:"notnull"`
	CreatedByID   uint                     `gorm:"notnull"`
	CreatedByRole enums.CourseUserRoleEnum `gorm:"notnull;size:10"`
	CreatedBy     *User                    ``
	UpdatedAt     time.Time                `gorm:"autoUpdateTime;notnull"`
	DeletedAt     gorm.DeletedAt           ``
	Version       uint                     `gorm:"notnull"`

	Name              string                      `gorm:"notnull;size:100"`
	Type              enums.CourseItemTypeEnum    `gorm:"notnull;size:10"`
	PointsMin         uint                        `gorm:"notnull"`
	PointsMax         uint                        `gorm:"notnull"`
	Mandatory         bool                        `gorm:"notnull"`
	StudyForm         enums.StudyFormEnum         `gorm:"notnull;size:10"`
	MaxAttempts       uint                        `gorm:"notnull"`
	AllowNegative     bool                        `gorm:"notnull"`
	ManagedBy         enums.CourseUserRoleEnum    `gorm:"notnull;size:10"`
	EvaluateByAttempt enums.EvaluateByAttemptEnum `gorm:"notnull:size:5"`
	IncludeInResults  bool                        `gorm:"notnull"`

	ActivityDetailID *uint ``
	TestDetailID     *uint ``
	GroupDetailID    *uint ``
	ParentID         *uint ``
	CourseID         uint  `gorm:"notnull"`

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
		item.IsViewable = item.CreatedByRole == enums.CourseUserRoleGarant || item.CreatedByID == userID
		if item.CreatedByRole == enums.CourseUserRoleGarant {
			item.IsManagable = item.ManagedBy == enums.CourseUserRoleTutor
		} else {
			item.IsManagable = item.CreatedByID == userID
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
