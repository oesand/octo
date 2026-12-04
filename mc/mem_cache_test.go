package mc

import (
	"errors"
	"sync"
	"testing"
	"time"
)

func TestJanitor_StopsWithoutTick(t *testing.T) {
	var cache MemCache
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()
	cache.janitor = ticker
	stop := make(chan struct{})
	done := make(chan struct{})
	go func() {
		cache.runJanitor(ticker, stop)
		close(done)
	}()
	ticker.Stop()
	close(stop)
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("janitor did not exit after stop signal")
	}
}

func TestJanitor_StaleTickerReleasesMutex(t *testing.T) {
	var cache MemCache
	ticker := time.NewTicker(time.Millisecond)
	defer ticker.Stop()
	done := make(chan struct{})
	go func() {
		cache.runJanitor(ticker, nil)
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("stale janitor did not exit")
	}
	if !cache.janitorMu.TryLock() {
		t.Fatal("janitor exited with janitorMu locked")
	}
	cache.janitorMu.Unlock()
}

func TestJanitor_ManualPurgeSignalsStopAndAllowsRestart(t *testing.T) {
	cache := New(WithJanitorInterval(time.Hour))
	var previous <-chan struct{}
	for i := 0; i < 2; i++ {
		cache.checkIfRunJanitor()
		cache.janitorMu.Lock()
		stop := cache.janitorStop
		cache.janitorMu.Unlock()
		if stop == nil || stop == previous {
			t.Fatal("janitor did not start with a new stop channel")
		}
		JanitorPurge(cache)
		select {
		case <-stop:
		default:
			t.Fatal("manual purge did not signal janitor to stop")
		}
		previous = stop
	}
}

// Test basic GetOrCreate and TryGet logic.
func TestMemCache_Basic(t *testing.T) {
	var mc MemCache
	providerCalls := 0

	v, err := GetOrCreate(&mc, "key", time.Second, func() (string, error) {
		providerCalls++
		return "value", nil
	})
	if err != nil || v != "value" {
		t.Fatalf("unexpected result: %v, %v", v, err)
	}

	// Should use cached value.
	found, ttl, v2 := TryGet[string](&mc, "key")
	if !found || v2 != "value" || ttl <= 0 {
		t.Fatalf("expected found cached value, got %v (%v, ttl=%v)", v2, found, ttl)
	}

	// Provider should not have been called again.
	if providerCalls != 1 {
		t.Fatalf("expected 1 provider call, got %d", providerCalls)
	}
}

func TestMemCache_NilValue(t *testing.T) {
	cache := New()
	t.Cleanup(func() {
		Forgot(cache, "nil")
		JanitorPurge(cache)
	})
	providerCalls := 0
	provider := func() (any, error) {
		providerCalls++
		return nil, nil
	}
	if value, err := GetOrCreate(cache, "nil", time.Hour, provider); err != nil || value != nil {
		t.Fatalf("unexpected initial value: %v, %v", value, err)
	}
	if found, ttl, value := TryGet[any](cache, "nil"); !found || ttl <= 0 || value != nil {
		t.Fatalf("unexpected cached nil: found=%v ttl=%v value=%v", found, ttl, value)
	}
	if value, err := GetOrCreate(cache, "nil", time.Hour, provider); err != nil || value != nil {
		t.Fatalf("unexpected cached value: %v, %v", value, err)
	}
	if providerCalls != 1 {
		t.Fatalf("provider called %d times, want 1", providerCalls)
	}
}

// Test expiration of keys.
func TestMemCache_Expiration(t *testing.T) {
	var mc MemCache
	_, err := GetOrCreate(&mc, "expiring", 10*time.Millisecond, func() (string, error) {
		return "soon", nil
	})
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(20 * time.Millisecond)

	found, _, _ := TryGet[string](&mc, "expiring")
	if found {
		t.Fatal("expected expired value not to be found")
	}
}

// Test provider error removes key.
func TestMemCache_ProviderError(t *testing.T) {
	var mc MemCache
	_, err := GetOrCreate(&mc, "bad", time.Second, func() (string, error) {
		return "", errors.New("fail")
	})
	if err == nil {
		t.Fatal("expected provider error")
	}

	found, _, _ := TryGet[string](&mc, "bad")
	if found {
		t.Fatal("expected failed key not cached")
	}
}

// Test janitor removes expired keys.
func TestMemCache_JanitorPurge(t *testing.T) {
	var mc MemCache

	// Add one expired, one active
	mc.entries.Store("a", &cacheEntry{expiredAt: time.Now().Add(-1 * time.Second), value: "old"})
	mc.entries.Store("b", &cacheEntry{expiredAt: time.Now().Add(time.Hour), value: "live"})

	stopped := mc.janitorPurge()
	if stopped {
		t.Fatal("expected janitor to continue (still live entry)")
	}

	mc.entries.Store("b", &cacheEntry{expiredAt: time.Now().Add(-1 * time.Second), value: "old"})
	stopped = mc.janitorPurge()
	if !stopped {
		t.Fatal("expected janitor to stop (no live entries)")
	}
}

func TestMemCache_JanitorPurgeSkipsBlockedProvider(t *testing.T) {
	for _, tc := range []struct {
		name string
		opts []Option
	}{
		{"expiration", nil},
		{"LRU", []Option{WithLruEviction(1)}},
		{"LFU", []Option{WithLfuEviction(1)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cache := New(append(tc.opts, WithJanitorInterval(time.Hour))...)
			for _, key := range []string{"busy", "other"} {
				if _, err := GetOrCreate(cache, key, time.Hour, func() (string, error) {
					return key, nil
				}); err != nil {
					t.Fatal(err)
				}
			}
			ExtendUntil(cache, "busy", time.Now().Add(-time.Hour))
			if tc.name == "expiration" {
				ExtendUntil(cache, "other", time.Now().Add(-time.Hour))
			}

			started := make(chan struct{})
			release := make(chan struct{})
			providerDone := make(chan error, 1)
			go func() {
				_, err := GetOrCreate(cache, "busy", time.Hour, func() (string, error) {
					close(started)
					<-release
					return "fresh", nil
				})
				providerDone <- err
			}()
			<-started
			purged := make(chan struct{})
			var stopped bool
			go func() {
				stopped = cache.janitorPurge()
				close(purged)
			}()
			defer func() {
				close(release)
				if err := <-providerDone; err != nil {
					t.Error(err)
				}
				<-purged
				if found, _, value := TryGet[string](cache, "busy"); !found || value != "fresh" {
					t.Error("provider's refreshed value was lost")
				}
				ExtendUntil(cache, "busy", time.Now().Add(-time.Hour))
				JanitorPurge(cache)
				if _, found := cache.entries.Load("busy"); found {
					t.Error("next purge did not clean the previously busy key")
				}
			}()

			select {
			case <-purged:
			case <-time.After(time.Second):
				t.Fatal("purge blocked on a running provider")
			}
			if stopped {
				t.Error("janitor stopped while a busy entry remained")
			}
			// Expiration still proceeds, but usage eviction stops at a busy worst key.
			_, found := cache.entries.Load("other")
			if found != (tc.name != "expiration") {
				t.Error("unexpected state of the other entry after purge")
			}
		})
	}
}

// Stress test: many goroutines and keys concurrently.
func TestMemCache_ConcurrentStress(t *testing.T) {
	var mc MemCache
	const goroutines = 100
	const keys = 20
	const iters = 50

	var wg sync.WaitGroup
	wg.Add(goroutines)
	for g := 0; g < goroutines; g++ {
		go func(id int) {
			defer wg.Done()
			for i := 0; i < iters; i++ {
				key := string(rune('a' + (i % keys)))
				v, err := GetOrCreate(&mc, key, 100*time.Millisecond, func() (string, error) {
					return key, nil
				})
				if err != nil {
					t.Errorf("provider error: %v", err)
				}
				if v != key {
					t.Errorf("expected %q got %q", key, v)
				}
			}
		}(g)
	}

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("timeout (possible deadlock)")
	}

	// Check cache has ≤ keys entries
	count := 0
	mc.entries.Range(func(_, _ any) bool { count++; return true })
	if count > keys {
		t.Fatalf("expected at most %d keys, got %d", keys, count)
	}
}

// Test invalid duration.
func TestMemCache_InvalidDuration(t *testing.T) {
	var mc MemCache
	_, err := GetOrCreate(&mc, "x", time.Millisecond, func() (string, error) {
		return "v", nil
	})
	if err == nil {
		t.Fatal("expected error for too short duration")
	}
}

func TestMemCache_Extend(t *testing.T) {
	var mc MemCache

	oldDuration := time.Now().Add(time.Second)
	newDuration := time.Now().Add(time.Hour)
	mc.entries.Store("b", &cacheEntry{expiredAt: oldDuration})

	ExtendUntil(&mc, "b", newDuration)

	ce, _ := mc.entries.Load("b")
	entry := ce.(*cacheEntry)
	if entry.expiredAt != newDuration {
		t.Errorf("expected %v, got %v", newDuration, entry.expiredAt)
	}
}

func TestMemCache_Forgot(t *testing.T) {
	var mc MemCache
	_, err := GetOrCreate(&mc, "x", time.Hour, func() (string, error) {
		return "value", nil
	})
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}

	if !Forgot(&mc, "x") {
		t.Fatal("expected key should be removed")
	}

	if has, _, _ := TryGet[string](&mc, "x"); has {
		t.Fatal("key still in cache")
	}
}
