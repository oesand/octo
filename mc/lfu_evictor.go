package mc

import (
	"container/list"
	"sync"
)

// WithLfuEviction returns an Option that configures the cache to use an
// LFU (least-frequently-used) usage evictor with the specified capacity.
// Capacity is enforced asynchronously: overflow wakes the background janitor.
//
// It panics:
//
// - if `capacity` is less than 1
//
// - if a usage evictor was already configured on the cache.
func WithLfuEviction(capacity int) Option {
	return func(cache *MemCache) {
		if capacity < 1 {
			panic("capacity must be greater than zero")
		}

		if cache.usageEvictor != nil {
			panic("evictor by usage already set")
		}

		cache.usageEvictor = newLfuEvictor(capacity)
	}
}

func newLfuEvictor(capacity int) *lfuEvictor {
	return &lfuEvictor{
		capacity:  capacity,
		entries:   make(map[string]*lfuEntry),
		freqLists: make(map[int]*list.List),
	}
}

type lfuEvictor struct {
	mu       sync.Mutex
	capacity int

	entries   map[string]*lfuEntry
	freqLists map[int]*list.List
}

type lfuEntry struct {
	key  string
	freq int
	elem *list.Element
}

func (lfu *lfuEvictor) Used(key string) bool {
	lfu.mu.Lock()
	defer lfu.mu.Unlock()

	// Existing entry
	if ent, ok := lfu.entries[key]; ok {
		lfu.bump(ent)
		return len(lfu.entries) > lfu.capacity
	}

	// New entry
	ent := &lfuEntry{
		key:  key,
		freq: 1,
	}

	ll := lfu.freqLists[1]
	if ll == nil {
		ll = list.New()
		lfu.freqLists[1] = ll
	}

	ent.elem = ll.PushBack(ent)
	lfu.entries[key] = ent
	return len(lfu.entries) > lfu.capacity
}

func (lfu *lfuEvictor) bump(ent *lfuEntry) {
	oldFreq := ent.freq
	ll := lfu.freqLists[oldFreq]
	ll.Remove(ent.elem)

	if ll.Len() == 0 {
		delete(lfu.freqLists, oldFreq)
	}

	ent.freq++

	newLL := lfu.freqLists[ent.freq]
	if newLL == nil {
		newLL = list.New()
		lfu.freqLists[ent.freq] = newLL
	}

	ent.elem = newLL.PushBack(ent)
}

func (lfu *lfuEvictor) PickWorst() (string, bool) {
	lfu.mu.Lock()
	defer lfu.mu.Unlock()
	return lfu.pickWorst()
}

// pickWorst requires mu to be held and only selects when capacity is exceeded.
func (lfu *lfuEvictor) pickWorst() (string, bool) {
	if len(lfu.entries) <= lfu.capacity {
		return "", false
	}
	var worst *lfuEntry
	for freq, ll := range lfu.freqLists {
		if worst == nil || freq < worst.freq {
			worst = ll.Front().Value.(*lfuEntry)
		}
	}
	return worst.key, true
}

func (lfu *lfuEvictor) Remove(key string) {
	lfu.mu.Lock()
	defer lfu.mu.Unlock()
	lfu.remove(key)
}

func (lfu *lfuEvictor) RemoveIfWorstAndExcess(key string) bool {
	lfu.mu.Lock()
	defer lfu.mu.Unlock()
	worst, ok := lfu.pickWorst()
	if !ok || worst != key {
		return false
	}
	return lfu.remove(key)
}

func (lfu *lfuEvictor) remove(key string) bool {
	ent, ok := lfu.entries[key]
	if !ok {
		return false
	}

	ll := lfu.freqLists[ent.freq]
	ll.Remove(ent.elem)
	delete(lfu.entries, key)

	if ll.Len() == 0 {
		delete(lfu.freqLists, ent.freq)
	}
	return true
}
