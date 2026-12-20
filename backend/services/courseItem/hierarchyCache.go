package services_course_item

import (
	"time"

	"github.com/jellydator/ttlcache/v3"
	"golang.org/x/sync/singleflight"
)

// hierarchyCacheTTL is only a safety net for changes made outside of the API (migrations, manual
// DB edits); changes done through the API invalidate the entry explicitly.
const hierarchyCacheTTL = 1 * time.Hour

// hierarchyCache caches course item hierarchies per course ID. Missing entries are loaded through
// the suppressed loader, so concurrent misses of the same course result in a single load.
type hierarchyCache struct {
	cache *ttlcache.Cache[uint, hierarchyNodes]
}

func newHierarchyCache(load func(courseId uint) (hierarchyNodes, bool)) *hierarchyCache {
	loader := ttlcache.NewSuppressedLoader[uint, hierarchyNodes](
		ttlcache.LoaderFunc[uint, hierarchyNodes](func(c *ttlcache.Cache[uint, hierarchyNodes], courseId uint) *ttlcache.Item[uint, hierarchyNodes] {
			nodes, ok := load(courseId)
			if !ok {
				return nil
			}
			return c.Set(courseId, nodes, ttlcache.DefaultTTL)
		}),
		&singleflight.Group{},
	)

	return &hierarchyCache{
		cache: ttlcache.New[uint, hierarchyNodes](
			ttlcache.WithTTL[uint, hierarchyNodes](hierarchyCacheTTL),
			ttlcache.WithDisableTouchOnHit[uint, hierarchyNodes](),
			ttlcache.WithLoader[uint, hierarchyNodes](loader),
		),
	}
}

// Start runs the cache's background cleanup of expired entries until the process exits.
func (c *hierarchyCache) Start() {
	go c.cache.Start()
}

// Get returns the hierarchy of the course, loading it on a cache miss.
func (c *hierarchyCache) Get(courseId uint) (hierarchyNodes, bool) {
	item := c.cache.Get(courseId)
	if item == nil {
		return nil, false
	}

	return item.Value(), true
}

// Invalidate drops the cached hierarchy of the course.
func (c *hierarchyCache) Invalidate(courseId uint) {
	c.cache.Delete(courseId)
}
