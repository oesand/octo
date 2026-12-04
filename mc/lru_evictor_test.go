package mc

import "testing"

func TestLRU_PickWorstOrder(t *testing.T) {
	lru := newLruEvictor(1)
	for _, key := range []string{"a", "b", "c", "d"} {
		lru.Used(key)
	}
	lru.Used("a")
	lru.Remove("missing")
	for _, want := range []string{"b", "c", "d"} {
		key, ok := lru.PickWorst()
		if !ok || key != want {
			t.Fatalf("picked %q, %v; want %q", key, ok, want)
		}
		if !lru.RemoveIfWorstAndExcess(key) {
			t.Fatal("worst key was not removed")
		}
	}
	if _, ok := lru.PickWorst(); ok {
		t.Fatal("picked a key without excess")
	}
}
