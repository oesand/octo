package mc

import (
	"container/list"
	"sync"
)

// WithLruEviction returns an Option that configures the cache to use an
// LRU (least-recently-used) usage evictor with the specified capacity.
// Capacity is enforced asynchronously: overflow wakes the background janitor.
//
// It panics:
//
// - if `capacity` is less than 1
//
// - if a usage evictor was already configured on the cache.
func WithLruEviction(capacity int) Option {
	return func(cache *MemCache) {
		if capacity < 1 {
			panic("capacity must be greater than zero")
		}

		if cache.usageEvictor != nil {
			panic("evictor by usage already set")
		}

		cache.usageEvictor = newLruEvictor(capacity)
	}
}

// newLruEvictor creates and initializes an LRU-based usage evictor with
// the provided capacity. The returned evictor tracks usage order so that
// oldest (least recently used) keys can be identified for eviction.
func newLruEvictor(capacity int) *lruEvictor {
	return &lruEvictor{
		capacity:     capacity,
		evictList:    list.New(),
		evictEntries: make(map[string]*list.Element, capacity),
	}
}

type lruEvictor struct {
	mu           sync.Mutex
	capacity     int
	evictList    *list.List
	evictEntries map[string]*list.Element
}

func (lru *lruEvictor) Used(key string) bool {
	lru.mu.Lock()
	defer lru.mu.Unlock()

	if ent, has := lru.evictEntries[key]; has {
		lru.evictList.MoveToFront(ent)
	} else {
		lru.evictEntries[key] = lru.evictList.PushFront(key)
	}
	return lru.evictList.Len() > lru.capacity
}

func (lru *lruEvictor) PickWorst() (string, bool) {
	lru.mu.Lock()
	defer lru.mu.Unlock()
	return lru.pickWorst()
}

// pickWorst requires mu to be held and only selects when capacity is exceeded.
func (lru *lruEvictor) pickWorst() (string, bool) {
	if lru.evictList.Len() <= lru.capacity {
		return "", false
	}
	return lru.evictList.Back().Value.(string), true
}

func (lru *lruEvictor) Remove(key string) {
	lru.mu.Lock()
	defer lru.mu.Unlock()
	lru.remove(key)
}

func (lru *lruEvictor) RemoveIfWorstAndExcess(key string) bool {
	lru.mu.Lock()
	defer lru.mu.Unlock()
	worst, ok := lru.pickWorst()
	if !ok || worst != key {
		return false
	}
	return lru.remove(key)
}

func (lru *lruEvictor) remove(key string) bool {
	if ent, has := lru.evictEntries[key]; has {
		lru.evictList.Remove(ent)
		delete(lru.evictEntries, key)
		return true
	}
	return false
}
