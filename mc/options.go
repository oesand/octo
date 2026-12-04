package mc

import "time"

// Option represents a function that modifies cache configuration.
type Option func(*MemCache)

// WithJanitorInterval sets the background janitor interval.
// Zero uses DefaultJanitorInterval. Applying a negative interval panics.
func WithJanitorInterval(interval time.Duration) Option {
	return func(m *MemCache) {
		if interval < 0 {
			panic("janitor interval must not be negative")
		}
		m.janitorInterval = interval
	}
}

type usageEvictor interface {
	// Used records usage and reports whether capacity is exceeded.
	Used(key string) bool
	PickWorst() (string, bool)
	Remove(key string)
	RemoveIfWorstAndExcess(key string) bool
}
