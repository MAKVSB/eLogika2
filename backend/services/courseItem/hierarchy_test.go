package services_course_item

import "testing"

func TestHierarchyNodesAncestors(t *testing.T) {
	n := hierarchyNodes{
		1: {ID: 1, Name: "Zkouška"},
		2: {ID: 2, ParentID: 1, Name: "Písemka"},
		3: {ID: 3, ParentID: 2, Name: "Test A"},
		4: {ID: 4, ParentID: 99, Name: "Orphan"},
		5: {ID: 5, ParentID: 6, Name: "Cycle A"},
		6: {ID: 6, ParentID: 5, Name: "Cycle B"},
	}

	if a, ok := n.ancestors(1); !ok || len(a) != 0 {
		t.Fatalf("root: got %v, %v", a, ok)
	}
	if a, ok := n.ancestors(3); !ok || len(a) != 2 || a[0].ID != 1 || a[1].ID != 2 {
		t.Fatalf("nested: got %v, %v", a, ok)
	}
	if _, ok := n.ancestors(4); ok {
		t.Fatal("missing parent must not be ok")
	}
	if _, ok := n.ancestors(5); ok {
		t.Fatal("cycle must not be ok")
	}
	if _, ok := n.ancestors(42); ok {
		t.Fatal("unknown item must not be ok")
	}
}

func TestHierarchyCacheLoadsAndInvalidates(t *testing.T) {
	loads := 0
	c := newHierarchyCache(func(courseId uint) (hierarchyNodes, bool) {
		loads++
		if courseId == 0 {
			return nil, false
		}
		return hierarchyNodes{courseId: {ID: courseId, Name: "Root"}}, true
	})

	if n, ok := c.Get(7); !ok || n[7].Name != "Root" || loads != 1 {
		t.Fatalf("miss must load (loads=%d)", loads)
	}
	if _, ok := c.Get(7); !ok || loads != 1 {
		t.Fatalf("hit must not load (loads=%d)", loads)
	}
	c.Invalidate(7)
	if _, ok := c.Get(7); !ok || loads != 2 {
		t.Fatalf("invalidated entry must reload (loads=%d)", loads)
	}
	if _, ok := c.Get(0); ok {
		t.Fatal("failed load must not be ok")
	}
}

func TestHierarchyReloadsOnceOnMiss(t *testing.T) {
	// The first load returns a stale hierarchy (without item 2), later loads the current one
	loads := 0
	c := newHierarchyCache(func(courseId uint) (hierarchyNodes, bool) {
		loads++
		if loads == 1 {
			return hierarchyNodes{1: {ID: 1, Name: "Old root"}}, true
		}
		return hierarchyNodes{
			1: {ID: 1, Name: "Root"},
			2: {ID: 2, ParentID: 1, Name: "New child"},
		}, true
	})
	h := &Hierarchy{cache: c, courseId: 7}

	if _, ok := h.Ancestors(1); !ok || loads != 1 {
		t.Fatalf("first lookup must load once (loads=%d)", loads)
	}
	if _, ok := h.Ancestors(1); !ok || loads != 1 {
		t.Fatalf("hit must not reload (loads=%d)", loads)
	}
	if a, ok := h.Ancestors(2); !ok || len(a) != 1 || a[0].Name != "Root" || loads != 2 {
		t.Fatalf("miss must reload once: got %v, %v (loads=%d)", a, ok, loads)
	}
	if _, ok := h.Ancestors(42); ok || loads != 2 {
		t.Fatalf("second miss must not reload again (loads=%d)", loads)
	}

	// A new view (next request) may reload again
	h2 := &Hierarchy{cache: c, courseId: 7}
	if _, ok := h2.Ancestors(42); ok || loads != 3 {
		t.Fatalf("new view must be able to reload (loads=%d)", loads)
	}
}

func TestHierarchyFailedLoad(t *testing.T) {
	loads := 0
	c := newHierarchyCache(func(courseId uint) (hierarchyNodes, bool) {
		loads++
		return nil, false
	})
	h := &Hierarchy{cache: c, courseId: 7}

	if _, ok := h.Ancestors(1); ok {
		t.Fatal("failed load must not be ok")
	}
	// Initial read + one reload
	if loads != 2 {
		t.Fatalf("expected 2 load attempts, got %d", loads)
	}
	// Further lookups only read the cache (loader still runs since nothing was cached)
	h.Ancestors(1)
	if loads != 3 {
		t.Fatalf("expected no extra reload, got %d loads", loads)
	}

	var nilH *Hierarchy
	if _, ok := nilH.Ancestors(1); ok {
		t.Fatal("nil hierarchy must not be ok")
	}
}
