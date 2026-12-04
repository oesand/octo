package mc

import (
	"testing"
	"time"
)

func TestWithJanitorInterval_RejectsNegativeInterval(t *testing.T) {
	for _, interval := range []time.Duration{-time.Nanosecond, -time.Second} {
		t.Run(interval.String(), func(t *testing.T) {
			expectPanic(t, func() {
				New(WithJanitorInterval(interval))
			})
		})
	}
}

func TestWithJanitorInterval_AllowsZeroAndPositiveInterval(t *testing.T) {
	for _, interval := range []time.Duration{0, time.Hour} {
		t.Run(interval.String(), func(t *testing.T) {
			cache := New(WithJanitorInterval(interval))
			t.Cleanup(func() {
				Forgot(cache, "key")
				JanitorPurge(cache)
			})
			value, err := GetOrCreate(cache, "key", time.Hour, func() (string, error) {
				return "value", nil
			})
			if err != nil || value != "value" {
				t.Fatalf("unexpected value: %q, %v", value, err)
			}
		})
	}
}
