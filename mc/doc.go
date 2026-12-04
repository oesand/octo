// Package mc provides a concurrent in-memory cache with per-entry expiration,
// optional LRU or LFU eviction, and per-key locking.
// Values are stored as any and accessed through generic package functions.
//
// # Creating a cache
//
//	cache := mc.New(
//		mc.WithJanitorInterval(30*time.Second),
//		mc.WithLruEviction(1000),
//	)
//
// Examples use the github.com/oesand/octo/mc and time imports. The zero value of
// MemCache is also usable, with the same defaults as New(): no capacity limit
// and a DefaultJanitorInterval of one minute. Do not copy a cache after use.
// Options configure a cache during construction; do not apply them concurrently
// with cache operations.
//
// To share a cache through Octo, use Inject and resolve it from the container:
//
//	container := octo.New()
//	registered := mc.Inject(container, mc.WithLruEviction(1000))
//	cache := octo.Resolve[*mc.MemCache](container)
//
// This also requires the github.com/oesand/octo import. Inject returns false
// when a cache is already registered, leaving its configuration unchanged.
// Passing nil as the container uses octo.DefaultContainer.
//
// # Reading and populating values
//
//	value, err := mc.GetOrCreate(cache, "user:42", time.Minute, func() (string, error) {
//		return "Alice", nil
//	})
//	found, ttl, cached := mc.TryGet[string](cache, "user:42")
//
// GetOrCreate returns a live cached value or calls the provider while holding
// the key's lock. Concurrent callers for the same key share a successful cached
// result rather than running providers simultaneously. Calls for different
// keys can run concurrently. There is no separate Set operation.
//
// The duration must be at least five milliseconds, even on a cache hit; an
// invalid duration returns an error without calling the provider. Expiration
// starts after the provider succeeds. A provider error returns its value and
// error without caching them and removes any expired entry for that key.
// Subsequent callers can retry the provider. A hit does not refresh the TTL,
// and its provider and requested duration do not replace the existing value.
//
// TryGet returns (found, remainingTTL, value). A missing or expired entry
// returns false, zero TTL, and the zero value of T; an expired entry is removed
// during the read. A cached nil is a hit and returns the zero value of T.
// For non-nil values, the stored value must be assertable to T or the call
// panics. Use a consistent value type for each key across callers.
//
// Cache operations protect entries, not the contents of stored pointers, maps,
// or slices. The caller must synchronize mutations to shared values.
//
// # Expiration and removal
//
//	extended := mc.ExtendUntil(cache, "user:42", time.Now().Add(2*time.Minute))
//	removed := mc.Forgot(cache, "user:42")
//
// ExtendUntil replaces the absolute expiration time of an existing entry and
// returns whether it exists. It can shorten the TTL or revive an expired entry
// that has not yet been removed. Forgot removes an existing entry and returns
// whether one was present, including an expired entry. Neither counts as usage
// for eviction.
//
// A background janitor starts lazily after a successful cache insertion. It
// removes expired entries on each interval and stops after observing an empty
// cache. A later insertion starts it again. There is no Close method.
// WithJanitorInterval(0) selects the default; a negative interval panics when
// the option is applied. Reads enforce expiration without waiting for cleanup.
// JanitorPurge runs a cleanup pass synchronously, primarily for tests. Cleanup
// skips busy keys rather than waiting for their providers or operations.
//
// # Capacity and eviction
//
// WithLruEviction removes the least recently used key when capacity is exceeded.
// WithLfuEviction removes the least frequently used key; ties select the key
// that entered its current frequency bucket earliest. A successful insertion,
// TryGet hit, or GetOrCreate hit counts as usage. Replacing an expired entry
// resets its usage history.
//
// Capacity is a number of entries, not a memory size. Enforcement is
// asynchronous: an insertion exceeding capacity wakes the janitor, so the
// cache can temporarily exceed the limit. A busy eviction candidate defers
// eviction until a later cleanup pass. Capacity must be positive, and only
// one eviction option may be applied, even if both options use the same policy;
// invalid capacity or multiple eviction options panic when applied.
//
// # Locking and provider constraints
//
// Providers must not call TryGet, GetOrCreate, ExtendUntil, or Forgot for the
// same cache and key, or wait for work that does so: the key lock is not
// reentrant. Dependencies between providers for different keys must be acyclic
// to avoid deadlock. These operations do not accept a context; cancellation of
// slow loading work must be implemented in the provider itself.
//
// KeyMutex[K] is also available separately for comparable keys. Its zero value
// is ready to use:
//
//	var locks mc.KeyMutex[string]
//	locks.Lock("user:42")
//	defer locks.Unlock("user:42")
//
// TryLock attempts acquisition without waiting for the key's lock and reports
// success. Unlock only after a successful Lock or TryLock; unlocking an unknown
// key panics. Different keys have independent locks, and internal lock entries
// are removed when there are no holders or waiters. Do not copy KeyMutex after
// use, and do not reacquire a held key with Lock in the same goroutine.
package mc
