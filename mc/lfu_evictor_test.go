package mc

import "testing"

func TestLFU_PickWorstOrder(t *testing.T) {
	lfu := newLfuEvictor(1)
	for _, key := range []string{"a", "b", "c", "d"} {
		lfu.Used(key)
	}
	lfu.Used("a")
	lfu.Used("b")
	lfu.Remove("missing")
	// Frequency 1: c, d; frequency 2: a, b, oldest first.
	for _, want := range []string{"c", "d", "a"} {
		key, ok := lfu.PickWorst()
		if !ok || key != want {
			t.Fatalf("picked %q, %v; want %q", key, ok, want)
		}
		if !lfu.RemoveIfWorstAndExcess(key) {
			t.Fatal("worst key was not removed")
		}
	}
	if _, ok := lfu.PickWorst(); ok {
		t.Fatal("picked a key without excess")
	}
}
