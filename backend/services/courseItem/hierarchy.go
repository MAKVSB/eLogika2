package services_course_item

import (
	"elogika.vsb.cz/backend/initializers"
	"elogika.vsb.cz/backend/models"
)

// HierarchyNode is a lightweight, read-only view of a course item's position in the course tree.
type HierarchyNode struct {
	ID       uint
	ParentID uint // 0 for top-level items
	Name     string
}

// hierarchyNodes maps course item ID to its node. It covers all (non-deleted) course items of a
// course regardless of the viewer's permissions. Instances are shared through the cache, so they
// must never be modified after creation.
type hierarchyNodes map[uint]HierarchyNode

// ancestors returns the ancestors of the given course item ordered from the top-level item down
// to the direct parent (empty for a top-level item). ok is false if the item or any of its
// ancestors is missing, or if the chain contains a cycle.
func (n hierarchyNodes) ancestors(courseItemID uint) (ancestors []HierarchyNode, ok bool) {
	current, found := n[courseItemID]
	if !found {
		return nil, false
	}

	seen := map[uint]bool{current.ID: true}
	for current.ParentID != 0 {
		parent, found := n[current.ParentID]
		if !found || seen[parent.ID] {
			return nil, false
		}
		seen[parent.ID] = true
		ancestors = append([]HierarchyNode{parent}, ancestors...)
		current = parent
	}

	return ancestors, true
}

// Hierarchy is a per-request view of a course's item hierarchy. It holds no data itself, every
// lookup reads the shared cache (which loads the course on a miss). When a lookup cannot be
// resolved (the item or one of its ancestors is missing), the course is dropped from the cache and
// read again, which reloads it from the DB. This happens at most once per Hierarchy instance.
// Not safe for concurrent use.
type Hierarchy struct {
	cache     *hierarchyCache
	courseId  uint
	refreshed bool
}

// Ancestors returns the ancestors of the given course item ordered from the top-level item down
// to the direct parent (empty for a top-level item). ok is false if the item cannot be resolved
// even after a reload (or loading failed).
func (h *Hierarchy) Ancestors(courseItemID uint) ([]HierarchyNode, bool) {
	if h == nil {
		return nil, false
	}

	if nodes, ok := h.cache.Get(h.courseId); ok {
		if ancestors, ok := nodes.ancestors(courseItemID); ok {
			return ancestors, true
		}
	}

	if h.refreshed {
		return nil, false
	}
	h.refreshed = true

	h.cache.Invalidate(h.courseId)
	nodes, ok := h.cache.Get(h.courseId)
	if !ok {
		return nil, false
	}
	return nodes.ancestors(courseItemID)
}

// sharedHierarchyCache is package level so that it is shared by all courseItemService instances.
// Its single loader (queryHierarchy) reads initializers.DB at load time, since the DB connection
// is not set up yet when the package is initialized.
var sharedHierarchyCache = newHierarchyCache(queryHierarchy)

func init() {
	sharedHierarchyCache.Start()
}

// GetHierarchy returns a view of the course's item hierarchy backed by the shared cache.
func (r *courseItemService) GetHierarchy(courseId uint) *Hierarchy {
	return &Hierarchy{cache: sharedHierarchyCache, courseId: courseId}
}

// InvalidateHierarchy drops the cached hierarchy of the course. Call it after the transaction
// that changed course items (create/update/delete/move) has been committed, otherwise a
// concurrent read could cache the old state again.
func (r *courseItemService) InvalidateHierarchy(courseId uint) {
	sharedHierarchyCache.Invalidate(courseId)
}

// queryHierarchy loads the hierarchy of the course from the DB.
func queryHierarchy(courseId uint) (hierarchyNodes, bool) {
	var items []*models.CourseItem
	if err := initializers.DB.
		Model(&models.CourseItem{}).
		Select("id", "parent_id", "name").
		Where("course_id = ?", courseId).
		Find(&items).Error; err != nil {
		return nil, false
	}

	nodes := make(hierarchyNodes, len(items))
	for _, item := range items {
		node := HierarchyNode{ID: item.ID, Name: item.Name}
		if item.ParentID != nil {
			node.ParentID = *item.ParentID
		}
		nodes[item.ID] = node
	}

	return nodes, true
}
