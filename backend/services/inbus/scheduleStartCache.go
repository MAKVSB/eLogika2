package inbus

import (
	"time"

	"github.com/jellydator/ttlcache/v3"
	"golang.org/x/sync/singleflight"
)

type scheduleKey struct {
	subjectVersionId uint
	semesterId       uint
}

const scheduleStartCacheTTL = 48 * time.Hour

type scheduleStartCache struct {
	cache *ttlcache.Cache[scheduleKey, time.Time]
}

func newScheduleStartCache(load func(subjectVersionId, semesterId uint) (time.Time, bool)) *scheduleStartCache {
	loader := ttlcache.NewSuppressedLoader[scheduleKey, time.Time](
		ttlcache.LoaderFunc[scheduleKey, time.Time](func(c *ttlcache.Cache[scheduleKey, time.Time], key scheduleKey) *ttlcache.Item[scheduleKey, time.Time] {
			earliest, ok := load(key.subjectVersionId, key.semesterId)
			if !ok {
				return nil
			}
			return c.Set(key, earliest, ttlcache.DefaultTTL)
		}),
		&singleflight.Group{},
	)

	return &scheduleStartCache{
		cache: ttlcache.New[scheduleKey, time.Time](
			ttlcache.WithTTL[scheduleKey, time.Time](scheduleStartCacheTTL),
			ttlcache.WithLoader[scheduleKey, time.Time](loader),
		),
	}
}

// Start runs the cache's background cleanup of expired entries until the process exits.
func (c *scheduleStartCache) Start() {
	go c.cache.Start()
}

func (c *scheduleStartCache) Get(subjectVersionId, semesterId uint) (time.Time, bool) {
	item := c.cache.Get(scheduleKey{subjectVersionId: subjectVersionId, semesterId: semesterId})
	if item == nil {
		return time.Time{}, false
	}

	return item.Value(), true
}
