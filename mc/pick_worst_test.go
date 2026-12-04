package mc

import (
	"sync"
	"testing"
)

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
