package services_course_item

import (
	"elogika.vsb.cz/backend/models"
	"elogika.vsb.cz/backend/modules/common"
	"elogika.vsb.cz/backend/modules/common/enums"
	"gorm.io/gorm"
)

func (r *CourseItemService) LoadTree(
	dbRef *gorm.DB,
	courseId uint,
	rootCourseItemID uint,
	userId uint,
	userRole enums.CourseUserRoleEnum,
	rootFilters *(func(*gorm.DB) *gorm.DB),
	childFilters *(func(*gorm.DB) *gorm.DB),
) (*models.CourseItem, *common.ErrorResponse) {
	roleBasedModfifier, err := r.RoleBasedFilter(dbRef, courseId, userRole, userId)
	if err != nil {
		return nil, err
	}

	newChildFilters := func(db *gorm.DB) *gorm.DB {
		if roleBasedModfifier != nil {
			db = (*roleBasedModfifier)(db)
		}
		if childFilters != nil {
			db = (*childFilters)(db)
		}
		return db
	}

	return r.courseItemRepo.LoadTree(dbRef, courseId, rootCourseItemID, rootFilters, &newChildFilters)
}

func (r *CourseItemService) LoadParentTree(
	dbRef *gorm.DB,
	courseId uint,
	rootCourseItemID uint,
	userId uint,
	userRole enums.CourseUserRoleEnum,
	rootFilters *(func(*gorm.DB) *gorm.DB),
	childFilters *(func(*gorm.DB) *gorm.DB),
) (*models.CourseItem, *common.ErrorResponse) {
	// roleBasedModfifier, err := r.RoleBasedFilter(dbRef, courseId, userRole, userId)
	// if err != nil {
	// 	return nil, err
	// }

	newChildFilters := func(db *gorm.DB) *gorm.DB {
		// if roleBasedModfifier != nil {
		// 	db = (*roleBasedModfifier)(db)
		// }
		if childFilters != nil {
			db = (*childFilters)(db)
		}
		return db
	}

	return r.courseItemRepo.LoadTree(dbRef, courseId, rootCourseItemID, rootFilters, &newChildFilters)
}

func (r *CourseItemService) LoadTreeCourse(
	dbRef *gorm.DB,
	courseId uint,
	userId uint,
	userRole enums.CourseUserRoleEnum,
	rootFilters *(func(*gorm.DB) *gorm.DB),
	childFilters *(func(*gorm.DB) *gorm.DB),
) (*models.CourseItem, *common.ErrorResponse) {
	roleBasedModfifier, err := r.RoleBasedFilter(dbRef, courseId, userRole, userId)
	if err != nil {
		return nil, err
	}

	newChildFilters := func(db *gorm.DB) *gorm.DB {
		if roleBasedModfifier != nil {
			db = (*roleBasedModfifier)(db)
		}
		if childFilters != nil {
			db = (*childFilters)(db)
		}
		return db
	}

	return r.courseItemRepo.LoadTreeCourse(dbRef, courseId, rootFilters, &newChildFilters)
}

func (r *CourseItemService) FindInTree(
	tree *models.CourseItem,
	searchedItemID uint,
) *models.CourseItem {
	if tree.ID == searchedItemID {
		return tree
	}

	for _, c := range tree.Children {
		res := r.FindInTree(c, searchedItemID)
		if res != nil {
			return res
		}
	}

	return nil
}
