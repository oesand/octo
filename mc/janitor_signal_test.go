package mc

import (
	"testing"
	"time"
)

type notifyingEvictor struct {
	usageEvictor
	removed chan string
}

func (evc *notifyingEvictor) RemoveIfWorstAndExcess(key string) bool {
	removed := evc.usageEvictor.RemoveIfWorstAndExcess(key)
	if removed {
		evc.removed <- key
	}
	return removed
}

func TestJanitor_EvictsOnOverflowWithoutTick(t *testing.T) {
	for _, tc := range []struct {
		name string
		opt  Option
	}{
		{"LRU", WithLruEviction(1)},
		{"LFU", WithLfuEviction(1)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cache := New(tc.opt, WithJanitorInterval(time.Hour))
			evc := &notifyingEvictor{cache.usageEvictor, make(chan string, 1)}
			cache.usageEvictor = evc
			t.Cleanup(func() {
				Forgot(cache, "a")
				Forgot(cache, "b")
				JanitorPurge(cache)
			})
			// Overflow must also wake the janitor after it has stopped and restarted.
			for range 2 {
				for _, key := range []string{"a", "b"} {
					if _, err := GetOrCreate(cache, key, time.Hour, func() (string, error) { return key, nil }); err != nil {
						t.Fatal(err)
					}
				}
				select {
				case key := <-evc.removed:
					if key != "a" {
						t.Fatalf("evicted %q, want a", key)
					}
				case <-time.After(time.Second):
					t.Fatal("overflow did not trigger eviction before the hourly tick")
				}
				if found, _, _ := TryGet[string](cache, "a"); found {
					t.Fatal("oldest entry remained after eviction")
				}
				if found, _, value := TryGet[string](cache, "b"); !found || value != "b" {
					t.Fatal("new entry was lost")
				}
				Forgot(cache, "b")
				JanitorPurge(cache)
			}
		})
	}
}

func TestJanitor_CoalescesOverflowRequests(t *testing.T) {
	cache := newManualPurgeCache(t, WithLruEviction(1))
	cache.janitorWake = make(chan struct{}, 1)
	if _, err := GetOrCreate(cache, "a", time.Hour, func() (int, error) { return 1, nil }); err != nil {
		t.Fatal(err)
	}
	if len(cache.janitorWake) != 0 {
		t.Fatal("requested a purge without exceeding capacity")
	}
	done := make(chan error, 1)
	go func() {
		for _, key := range []string{"b", "c", "d"} {
			if _, err := GetOrCreate(cache, key, time.Hour, func() (int, error) { return 1, nil }); err != nil {
				done <- err
				return
			}
		}
		done <- nil
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("cache writes blocked on pending purge requests")
	}
	if len(cache.janitorWake) != 1 {
		t.Fatal("overflow requests were not coalesced into one pending signal")
	}
}

func TestJanitor_TimerStillPurgesWithoutOverflow(t *testing.T) {
	cache := New(WithJanitorInterval(time.Millisecond))
	if _, err := GetOrCreate(cache, "a", 5*time.Millisecond, func() (int, error) { return 1, nil }); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { Forgot(cache, "a"); JanitorPurge(cache) })
	cache.janitorMu.Lock()
	stop := cache.janitorStop
	cache.janitorMu.Unlock()
	if stop != nil {
		select {
		case <-stop:
		case <-time.After(time.Second):
			t.Fatal("timer did not purge the expired entry")
		}
	}
	if _, found := cache.entries.Load("a"); found {
		t.Fatal("expired entry was left in the cache")
	}
}
