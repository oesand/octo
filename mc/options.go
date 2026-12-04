package mc

import (
	"iter"
	"time"
)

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
	Used(key string)
	GetExcess() int
	IterWorst() iter.Seq[string]
	Remove(key string)
	RemoveIfExcess(key string) bool
}
