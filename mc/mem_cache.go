package mc

import (
	"errors"
	"sync"
	"time"

	"github.com/oesand/octo"
)

const DefaultJanitorInterval = 1 * time.Minute

// Inject injects a MemCache into the container if not already registered.
func Inject(container *octo.Container, options ...Option) bool {
	return octo.TryInject[*MemCache](container, func(container *octo.Container) *MemCache {
		return New(options...)
	})
}

func New(options ...Option) *MemCache {
	cache := new(MemCache)

	for _, option := range options {
		option(cache)
	}

	return cache
}

// MemCache represents a thread-safe in-memory cache with key-based locking.
// Each entry expires automatically after a given duration and is purged by a janitor goroutine.
type MemCache struct {
	keyedMu KeyMutex[string]
	entries sync.Map

	usageEvictor usageEvictor

	janitorMu       sync.Mutex
	janitorInterval time.Duration
	janitor         *time.Ticker
	janitorStop     chan struct{}
	janitorWake     chan struct{}
}

type cacheEntry struct {
	expiredAt time.Time
	value     any
}

func (cache *MemCache) checkIfRunJanitor() {
	cache.janitorMu.Lock()
	defer cache.janitorMu.Unlock()

	if cache.janitor != nil {
		return
	}

	interval := cache.janitorInterval
	if interval == 0 {
		interval = DefaultJanitorInterval
	}
	janitor := time.NewTicker(interval)
	stop := make(chan struct{})
	wake := make(chan struct{}, 1)
	cache.janitor = janitor
	cache.janitorStop = stop
	cache.janitorWake = wake
	go cache.runJanitor(janitor, stop, wake)
}

func (cache *MemCache) runJanitor(janitor *time.Ticker, stop, wake <-chan struct{}) {
	for {
		select {
		case <-stop:
			return
		case <-janitor.C:
		case <-wake:
		}
		cache.janitorMu.Lock()
		current := cache.janitor == janitor
		cache.janitorMu.Unlock()
		if !current {
			return
		}
		if cache.janitorPurge() {
			break
		}
	}
}

func (cache *MemCache) requestJanitorPurge() {
	cache.janitorMu.Lock()
	defer cache.janitorMu.Unlock()
	// Keep at most one pending request; never block a cache writer.
	select {
	case cache.janitorWake <- struct{}{}:
	default:
	}
}

func (cache *MemCache) removeFromEvictor(key string) {
	if evc := cache.usageEvictor; evc != nil {
		evc.Remove(key)
	}
}

func (cache *MemCache) pushUsedToEvictor(key string) bool {
	if evc := cache.usageEvictor; evc != nil {
		return evc.Used(key)
	}
	return false
}

func (cache *MemCache) janitorPurge() bool {
	now := time.Now()

	var remainEntries bool

	cache.entries.Range(func(k, _ interface{}) bool {
		key := k.(string)
		if !cache.keyedMu.TryLock(key) {
			remainEntries = true
			return true
		}

		// Range may have observed an entry that was since removed or replaced.
		e, has := cache.entries.Load(key)
		if !has {
			cache.keyedMu.Unlock(key)
			return true
		}

		entry := e.(*cacheEntry)
		if now.Before(entry.expiredAt) {
			cache.keyedMu.Unlock(key)
			remainEntries = true
			return true
		}

		cache.entries.Delete(key)
		cache.removeFromEvictor(key)
		cache.keyedMu.Unlock(key)
		return true
	})

	if remainEntries {
		if evc := cache.usageEvictor; evc != nil {
			for {
				key, ok := evc.PickWorst()
				if !ok {
					break
				}
				// A busy or changed candidate is retried on the next purge.
				if !cache.keyedMu.TryLock(key) {
					break
				}
				removed := evc.RemoveIfWorstAndExcess(key)
				if removed {
					cache.entries.Delete(key)
				}
				cache.keyedMu.Unlock(key)
				if !removed {
					break
				}
			}
		}
	}

	if !remainEntries {
		cache.janitorMu.Lock()
		defer cache.janitorMu.Unlock()
		// Coordinate with writers checking whether a janitor must be started.
		cache.entries.Range(func(_, _ any) bool {
			remainEntries = true
			return false
		})
		if remainEntries {
			return false
		}
		if cache.janitor != nil {
			cache.janitor.Stop()
			cache.janitor = nil
			cache.janitorWake = nil
			if cache.janitorStop != nil {
				close(cache.janitorStop)
				cache.janitorStop = nil
			}
		}
		return true
	}
	return false
}

// TryGet attempts to retrieve a value from the cache.
// Returns (found, ttl, value). If the key is expired or missing, found=false.
func TryGet[T any](cache *MemCache, key string) (bool, time.Duration, T) {
	cache.keyedMu.Lock(key)
	defer cache.keyedMu.Unlock(key)

	var nilVal T
	e, ok := cache.entries.Load(key)
	if !ok {
		return false, 0, nilVal
	}

	entry := e.(*cacheEntry)
	ttl := time.Until(entry.expiredAt)
	if ttl <= 0 {
		cache.entries.Delete(key)
		cache.removeFromEvictor(key)
		return false, 0, nilVal
	}
	cache.pushUsedToEvictor(key)

	if entry.value == nil {
		return true, ttl, nilVal
	}
	return true, ttl, entry.value.(T)
}

// GetOrCreate retrieves the value for a key or generates it using the provider.
// If the key is expired or missing, provider() is called and stored for the specified duration.
//
// The provider runs while the key is locked. It must not directly or indirectly
// call TryGet, GetOrCreate, ExtendUntil, or Forgot for the same cache and key,
// or wait for work that does so: these calls would deadlock.
// Providers accessing other keys must avoid circular dependencies between keys
// (for example, a provider for "a" waiting for "b" while a provider for "b" waits for "a").
func GetOrCreate[T any](cache *MemCache, key string, d time.Duration, provider func() (T, error)) (T, error) {
	var nilVal T
	if d < 5*time.Millisecond {
		return nilVal, errors.New("cache duration must be least 5 milliseconds")
	}

	var overflow bool
	cache.keyedMu.Lock(key)
	defer func() {
		cache.keyedMu.Unlock(key)
		// Wake only after releasing the key, so eviction can lock the new entry.
		if overflow {
			cache.requestJanitorPurge()
		}
	}()

	var entry *cacheEntry
	e, has := cache.entries.Load(key)
	if has {
		entry = e.(*cacheEntry)
		if time.Now().Before(entry.expiredAt) {
			cache.pushUsedToEvictor(key)
			if entry.value == nil {
				return nilVal, nil
			}
			return entry.value.(T), nil
		}
	}

	value, err := provider()
	if err != nil {
		if has {
			cache.entries.Delete(key)
			cache.removeFromEvictor(key)
		}
		return value, err
	}

	if !has {
		entry = &cacheEntry{}
		cache.entries.Store(key, entry)
	} else {
		cache.removeFromEvictor(key)
	}

	entry.expiredAt = time.Now().Add(d)
	entry.value = value

	cache.checkIfRunJanitor()
	overflow = cache.pushUsedToEvictor(key)

	return value, nil
}

// ExtendUntil changes expiration time of cache entry if exists
func ExtendUntil(cache *MemCache, key string, expiredAt time.Time) bool {
	cache.keyedMu.Lock(key)
	defer cache.keyedMu.Unlock(key)

	var entry *cacheEntry
	ce, has := cache.entries.Load(key)
	if !has {
		return false
	}

	entry = ce.(*cacheEntry)
	entry.expiredAt = expiredAt
	return true
}

// Forgot removes cache entry if exists
func Forgot(cache *MemCache, key string) bool {
	cache.keyedMu.Lock(key)
	defer cache.keyedMu.Unlock(key)

	_, has := cache.entries.LoadAndDelete(key)
	cache.removeFromEvictor(key)
	return has
}

// JanitorPurge force run janitor purge.
//
// It is recommended to use it only in tests for immediate launch.
func JanitorPurge(cache *MemCache) {
	cache.janitorPurge()
}
