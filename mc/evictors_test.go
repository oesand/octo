package mc

import (
	"sync"
	"testing"
	"time"
)

// These tests control purge interleavings themselves, without a background worker.
func newManualPurgeCache(t *testing.T, options ...Option) *MemCache {
	t.Helper()
	cache := New(options...)
	cache.janitor = time.NewTicker(time.Hour)
	t.Cleanup(func() {
		cache.entries.Range(func(key, _ any) bool {
			Forgot(cache, key.(string))
			return true
		})
		JanitorPurge(cache)
	})
	return cache
}

type pausedPickEvictor struct {
	usageEvictor
	ready  chan struct{}
	resume chan struct{}
}

func (evc *pausedPickEvictor) PickWorst() (string, bool) {
	key, ok := evc.usageEvictor.PickWorst()
	if ok {
		close(evc.ready)
		<-evc.resume
	}
	return key, ok
}

func TestJanitorPurge_DoesNotEvictUpdatedCandidate(t *testing.T) {
	for _, tc := range []struct {
		name string
		opt  Option
	}{
		{"LRU", WithLruEviction(2)},
		{"LFU", WithLfuEviction(2)},
	} {
		for _, recreate := range []bool{false, true} {
			name := "hit"
			if recreate {
				name = "recreate"
			}
			t.Run(tc.name+"/"+name, func(t *testing.T) {
				cache := newManualPurgeCache(t, tc.opt)
				t.Cleanup(func() {
					for _, key := range []string{"a", "b", "c"} {
						Forgot(cache, key)
					}
					JanitorPurge(cache)
				})
				for _, key := range []string{"a", "b", "c"} {
					if _, err := GetOrCreate(cache, key, time.Hour, func() (string, error) { return key, nil }); err != nil {
						t.Fatal(err)
					}
				}
				evc := &pausedPickEvictor{cache.usageEvictor, make(chan struct{}), make(chan struct{})}
				cache.usageEvictor = evc
				done := make(chan struct{})
				go func() { JanitorPurge(cache); close(done) }()
				defer func() { close(evc.resume); <-done }()
				select {
				case <-evc.ready:
				case <-time.After(time.Second):
					t.Fatal("purge did not select a candidate")
				}
				if recreate {
					Forgot(cache, "a")
					if _, err := GetOrCreate(cache, "a", time.Hour, func() (string, error) { return "fresh", nil }); err != nil {
						t.Fatal(err)
					}
				} else {
					TryGet[string](cache, "a")
				}
				evc.resume <- struct{}{}
				select {
				case <-done:
				case <-time.After(time.Second):
					t.Fatal("purge did not finish")
				}
				if found, _, _ := TryGet[string](cache, "a"); !found {
					t.Error("updated candidate was evicted")
				}
				if _, found := cache.entries.Load("b"); !found {
					t.Error("purge did not defer eviction after the candidate changed")
				}
				cache.usageEvictor = evc.usageEvictor
				JanitorPurge(cache)
				if _, found := cache.entries.Load("b"); found {
					t.Error("next purge did not evict the current worst key")
				}
			})
		}
	}
}

func TestJanitorPurge_DefersBusyWorstUntilNextPurge(t *testing.T) {
	for _, opt := range []Option{WithLruEviction(1), WithLfuEviction(1)} {
		cache := newManualPurgeCache(t, opt)
		for _, key := range []string{"a", "b"} {
			if _, err := GetOrCreate(cache, key, time.Hour, func() (string, error) { return key, nil }); err != nil {
				t.Fatal(err)
			}
		}
		cache.keyedMu.Lock("a")
		done := make(chan struct{})
		go func() { JanitorPurge(cache); close(done) }()
		select {
		case <-done:
		case <-time.After(time.Second):
			cache.keyedMu.Unlock("a")
			t.Fatal("purge blocked on the busy worst key")
		}
		cache.keyedMu.Unlock("a")
		for _, key := range []string{"a", "b"} {
			if _, found := cache.entries.Load(key); !found {
				t.Errorf("eviction was not deferred for %q", key)
			}
		}
		JanitorPurge(cache)
		if _, found := cache.entries.Load("a"); found {
			t.Error("next purge did not evict the formerly busy key")
		}
		Forgot(cache, "b")
		JanitorPurge(cache)
	}
}

func TestJanitorPurge_DoesNotEvictAfterSpaceIsFreed(t *testing.T) {
	for _, tc := range []struct {
		name string
		opt  Option
	}{
		{"LRU", WithLruEviction(2)},
		{"LFU", WithLfuEviction(2)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cache := newManualPurgeCache(t, tc.opt)
			for _, key := range []string{"a", "b", "c"} {
				if _, err := GetOrCreate(cache, key, time.Hour, func() (string, error) {
					return key, nil
				}); err != nil {
					t.Fatal(err)
				}
			}
			evc := &pausedPickEvictor{cache.usageEvictor, make(chan struct{}), make(chan struct{})}
			cache.usageEvictor = evc
			defer close(evc.resume)
			done := make(chan struct{})
			go func() { JanitorPurge(cache); close(done) }()
			select {
			case <-evc.ready:
			case <-time.After(time.Second):
				t.Fatal("purge did not select eviction candidates")
			}
			Forgot(cache, "b")
			evc.resume <- struct{}{}
			select {
			case <-done:
			case <-time.After(time.Second):
				t.Fatal("purge did not complete")
			}
			for _, key := range []string{"a", "c"} {
				if found, _, value := TryGet[string](cache, key); !found || value != key {
					t.Errorf("entry %q was unnecessarily evicted", key)
				}
				Forgot(cache, key)
			}
			JanitorPurge(cache)
		})
	}
}

func expectPanic(t *testing.T, fn func()) {
	t.Helper()
	defer func() {
		if r := recover(); r == nil {
			t.Fatalf("expected panic but none occurred")
		}
	}()
	fn()
}

func TestWithLruEviction_SetsEvictor(t *testing.T) {
	c := New(WithLruEviction(3))

	if c.usageEvictor == nil {
		t.Fatalf("usageEvictor must be set")
	}

	lru, ok := c.usageEvictor.(*lruEvictor)
	if !ok {
		t.Fatalf("expected *lruEvictor, got %T", c.usageEvictor)
	}

	if lru.capacity != 3 {
		t.Fatalf("unexpected capacity: got %d want %d", lru.capacity, 3)
	}
}

func TestWithLruEviction_PanicsOnInvalidCapacity(t *testing.T) {
	expectPanic(t, func() {
		New(WithLruEviction(0))
	})
}

func TestWithLruEviction_PanicsIfAlreadySet(t *testing.T) {
	expectPanic(t, func() {
		New(WithLruEviction(2), WithLruEviction(4))
	})
}

func TestWithLfuEviction_SetsEvictor(t *testing.T) {
	c := New(WithLfuEviction(5))

	if c.usageEvictor == nil {
		t.Fatalf("usageEvictor must be set")
	}

	lfu, ok := c.usageEvictor.(*lfuEvictor)
	if !ok {
		t.Fatalf("expected *lfuEvictor, got %T", c.usageEvictor)
	}

	if lfu.capacity != 5 {
		t.Fatalf("unexpected capacity: got %d want %d", lfu.capacity, 5)
	}
}

func TestWithLfuEviction_PanicsOnInvalidCapacity(t *testing.T) {
	expectPanic(t, func() {
		New(WithLfuEviction(0))
	})
}

func TestWithLfuEviction_PanicsIfAlreadySet(t *testing.T) {
	expectPanic(t, func() {
		New(WithLfuEviction(2), WithLfuEviction(3))
	})
}

func TestMemCache_LruEvictionIntegration(t *testing.T) {
	c := newManualPurgeCache(t, WithLruEviction(2))

	// Create three entries; none expire immediately
	if _, err := GetOrCreate[string](c, "a", time.Hour, func() (string, error) { return "va", nil }); err != nil {
		t.Fatal(err)
	}
	if _, err := GetOrCreate[string](c, "b", time.Hour, func() (string, error) { return "vb", nil }); err != nil {
		t.Fatal(err)
	}
	if _, err := GetOrCreate[string](c, "c", time.Hour, func() (string, error) { return "vc", nil }); err != nil {
		t.Fatal(err)
	}

	// At this point LRU should consider "a" the worst (oldest)
	JanitorPurge(c)

	if ok, _, _ := TryGet[string](c, "a"); ok {
		t.Fatalf("expected key a to be evicted by LRU")
	}
	if ok, _, v := TryGet[string](c, "b"); !ok || v != "vb" {
		t.Fatalf("expected key b to remain, got %v %v", ok, v)
	}
	if ok, _, v := TryGet[string](c, "c"); !ok || v != "vc" {
		t.Fatalf("expected key c to remain, got %v %v", ok, v)
	}
}

func TestMemCache_LfuEvictionIntegration(t *testing.T) {
	c := newManualPurgeCache(t, WithLfuEviction(2))

	// Create three entries
	if _, err := GetOrCreate[string](c, "a", time.Hour, func() (string, error) { return "va", nil }); err != nil {
		t.Fatal(err)
	}
	if _, err := GetOrCreate[string](c, "b", time.Hour, func() (string, error) { return "vb", nil }); err != nil {
		t.Fatal(err)
	}
	if _, err := GetOrCreate[string](c, "c", time.Hour, func() (string, error) { return "vc", nil }); err != nil {
		t.Fatal(err)
	}

	// Increase usage of "b" so it becomes more frequently used
	for i := 0; i < 3; i++ {
		if ok, _, _ := TryGet[string](c, "b"); !ok {
			t.Fatalf("expected key b to exist during bump")
		}
	}

	// Now LFU should evict the least frequently used key ("a")
	JanitorPurge(c)

	if ok, _, _ := TryGet[string](c, "a"); ok {
		t.Fatalf("expected key a to be evicted by LFU")
	}
	if ok, _, v := TryGet[string](c, "b"); !ok || v != "vb" {
		t.Fatalf("expected key b to remain, got %v %v", ok, v)
	}
	if ok, _, v := TryGet[string](c, "c"); !ok || v != "vc" {
		t.Fatalf("expected key c to remain, got %v %v", ok, v)
	}
}

func TestGetOrCreate_ExpiredValueResetsLfuUsage(t *testing.T) {
	for _, purgeFirst := range []bool{false, true} {
		name := "refresh"
		if purgeFirst {
			name = "purge_then_refresh"
		}
		t.Run(name, func(t *testing.T) {
			cache := newManualPurgeCache(t, WithLfuEviction(2))
			t.Cleanup(func() {
				for _, key := range []string{"a", "b", "c"} {
					Forgot(cache, key)
				}
				JanitorPurge(cache)
			})
			get := func(key, want string) {
				t.Helper()
				value, err := GetOrCreate(cache, key, time.Hour, func() (string, error) {
					return want, nil
				})
				if err != nil || value != want {
					t.Fatalf("unexpected value for %q: value=%q err=%v", key, value, err)
				}
			}
			for i := 0; i < 4; i++ {
				get("a", "old")
			}
			get("b", "b")
			get("b", "b")
			ExtendUntil(cache, "a", time.Now().Add(-time.Hour))
			if purgeFirst {
				JanitorPurge(cache)
			}
			get("a", "fresh")
			get("c", "c")
			JanitorPurge(cache)
			for _, key := range []string{"a", "b", "c"} {
				found, _, value := TryGet[string](cache, key)
				if found != (key != "a") || (found && value != key) {
					t.Errorf("unexpected LFU result for %q: found=%v value=%q", key, found, value)
				}
			}
		})
	}
}

func TestGetOrCreate_HitsUpdateEvictionUsage(t *testing.T) {
	for _, tc := range []struct {
		name   string
		option Option
		hits   []string
		evict  string
	}{
		{"LRU", WithLruEviction(2), []string{"a"}, "b"},
		{"LFU", WithLfuEviction(2), []string{"a", "a", "b"}, "c"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cache := newManualPurgeCache(t, tc.option)
			t.Cleanup(func() {
				for _, key := range []string{"a", "b", "c"} {
					Forgot(cache, key)
				}
				JanitorPurge(cache)
			})
			for _, key := range []string{"a", "b"} {
				if _, err := GetOrCreate(cache, key, time.Hour, func() (string, error) {
					return key, nil
				}); err != nil {
					t.Fatal(err)
				}
			}
			for _, key := range tc.hits {
				value, err := GetOrCreate(cache, key, time.Hour, func() (string, error) {
					t.Fatal("provider called on cache hit")
					return "", nil
				})
				if err != nil || value != key {
					t.Fatalf("unexpected cache hit: value=%q err=%v", value, err)
				}
			}
			if _, err := GetOrCreate(cache, "c", time.Hour, func() (string, error) {
				return "c", nil
			}); err != nil {
				t.Fatal(err)
			}
			JanitorPurge(cache)
			for _, key := range []string{"a", "b", "c"} {
				found, _, value := TryGet[string](cache, key)
				if found != (key != tc.evict) || (found && value != key) {
					t.Errorf("unexpected entry %q after eviction: found=%v value=%q", key, found, value)
				}
			}
		})
	}
}

type blockingRemoveEvictor struct {
	usageEvictor
	removed chan struct{}
	resume  chan struct{}
}

func (evc *blockingRemoveEvictor) Remove(key string) {
	evc.usageEvictor.Remove(key)
	close(evc.removed)
	<-evc.resume
}

func TestJanitorPurge_KeepsRunningWhenEntryAddedDuringCleanup(t *testing.T) {
	cache := New(WithLruEviction(2))
	// Represent a running janitor without scheduling a background purge.
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()
	cache.janitor = ticker
	cache.entries.Store("old", &cacheEntry{expiredAt: time.Now().Add(-time.Hour)})
	cache.usageEvictor.Used("old")
	evc := &blockingRemoveEvictor{
		usageEvictor: cache.usageEvictor,
		removed:      make(chan struct{}),
		resume:       make(chan struct{}),
	}
	cache.usageEvictor = evc
	defer close(evc.resume)

	done := make(chan bool, 1)
	go func() { done <- cache.janitorPurge() }()
	select {
	case <-evc.removed:
	case <-time.After(time.Second):
		t.Fatal("purge did not remove the expired entry")
	}

	_, err := GetOrCreate(cache, "new", time.Hour, func() (string, error) {
		return "fresh", nil
	})
	if err != nil {
		t.Fatal(err)
	}
	evc.resume <- struct{}{}

	select {
	case stopped := <-done:
		if stopped {
			t.Error("janitor stopped despite a newly added entry")
		}
	case <-time.After(time.Second):
		t.Fatal("purge did not complete")
	}
	cache.janitorMu.Lock()
	running := cache.janitor != nil
	cache.janitorMu.Unlock()
	if !running {
		t.Error("new entry was left without a janitor")
	}
}

func TestPickWorst_RechecksCandidateAndCapacity(t *testing.T) {
	for _, tc := range []struct {
		name       string
		newEvictor func(int) usageEvictor
	}{
		{"LRU", func(capacity int) usageEvictor { return newLruEvictor(capacity) }},
		{"LFU", func(capacity int) usageEvictor { return newLfuEvictor(capacity) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			evc := tc.newEvictor(2)
			if _, ok := evc.PickWorst(); ok {
				t.Fatal("empty evictor returned a candidate")
			}
			evc.Used("a")
			evc.Used("b")
			if _, ok := evc.PickWorst(); ok {
				t.Fatal("picked without excess")
			}
			evc.Used("c")
			key, ok := evc.PickWorst()
			if !ok || key != "a" {
				t.Fatalf("picked %q, %v; want a", key, ok)
			}
			if again, ok := evc.PickWorst(); !ok || again != key {
				t.Fatal("picking changed the evictor")
			}
			evc.Used("a")
			if evc.RemoveIfWorstAndExcess(key) {
				t.Fatal("removed a candidate that is no longer worst")
			}
			key, ok = evc.PickWorst()
			if !ok || key != "b" {
				t.Fatalf("picked %q, %v; want b", key, ok)
			}
			evc.Remove("c")
			if evc.RemoveIfWorstAndExcess(key) {
				t.Fatal("removed after space was freed")
			}
			evc.Used("c")
			if evc.RemoveIfWorstAndExcess("missing") {
				t.Fatal("removed a nonexistent key")
			}
			if !evc.RemoveIfWorstAndExcess("b") {
				t.Fatal("did not remove the current worst")
			}
			if _, ok := evc.PickWorst(); ok {
				t.Fatal("still exceeding capacity after removal")
			}
		})
	}
}

func TestPickWorst_UpdatedKeyCanStillBeWorst(t *testing.T) {
	for _, evc := range []usageEvictor{newLruEvictor(1), newLfuEvictor(1)} {
		evc.Used("a")
		evc.Used("b")
		evc.PickWorst()
		evc.Used("a")
		evc.Used("b")
		evc.Used("b")
		if !evc.RemoveIfWorstAndExcess("a") {
			t.Error("updated key that is still worst was not removed")
		}
	}
}

func TestPickWorst_ConcurrentAccess(t *testing.T) {
	for _, evc := range []usageEvictor{newLruEvictor(2), newLfuEvictor(2)} {
		var wg sync.WaitGroup
		for i := range 20 {
			wg.Go(func() {
				key := string(rune('a' + i))
				for range 50 {
					evc.Used(key)
					if worst, ok := evc.PickWorst(); ok {
						evc.RemoveIfWorstAndExcess(worst)
					}
					evc.Remove(key)
				}
			})
		}
		wg.Wait()
		if _, ok := evc.PickWorst(); ok {
			t.Fatal("removed keys left in evictor")
		}
	}
}
