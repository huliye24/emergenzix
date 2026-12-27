package strategy

import (
	"container/list"
	"fmt"
	"math"
	"strings"
)

const (
	// KILFE19ValueBytes is the accounted byte width of one float64 result value.
	KILFE19ValueBytes = 8
	// KILFE19MetricBytes and KILFE19CostBytes are the accounted widths of the
	// scalar metric and cost fields stored with every payload.
	KILFE19MetricBytes = 8
	KILFE19CostBytes   = 8
	// KILFE19PayloadOverheadBytes is the fixed per-payload accounting overhead.
	KILFE19PayloadOverheadBytes = KILFE19MetricBytes + KILFE19CostBytes
)

// KILFE19CacheKey is the exact identity of one immutable FE evaluation result.
// Every field participates in map equality: a result is never reused across a
// different expression/subtree hash, dataset manifest, feature, evaluator,
// version, cohort, split, cutoff, cost identity or metric identity. Required
// fields are ExprHash, DatasetManifest, Feature, Evaluator, Version, Cohort,
// Split and Cutoff; CostIdentity and MetricIdentity are included verbatim when
// supplied. Cutoff is an opaque caller-supplied token: this cache performs no
// clock reads and never compares cutoffs by time ordering, only for equality.
type KILFE19CacheKey struct {
	KILFE19ExprHash        string
	KILFE19DatasetManifest string
	KILFE19Feature         string
	KILFE19Evaluator       string
	KILFE19Version         string
	KILFE19Cohort          string
	KILFE19Split           string
	KILFE19Cutoff          string
	KILFE19CostIdentity    string
	KILFE19MetricIdentity  string
}

// KILFE19Payload is the immutable evaluation result stored in the memo cache.
// Values must be non-empty, bounded and finite; Metric and Cost must be finite.
// The cache deep-copies Values on every store and every read, so callers can
// never alias cached data.
type KILFE19Payload struct {
	KILFE19Values []float64
	KILFE19Metric float64
	KILFE19Cost   float64
}

// KILFE19CacheConfig bounds the cache. All fields must be positive.
// KILFE19MaxEntries is the maximum entry count, KILFE19MaxBytes the maximum
// total accounted bytes (key bytes plus payload bytes per entry),
// KILFE19MaxValuesPerEntry the maximum value count per payload,
// KILFE19MaxEntryBytes the maximum accounted payload bytes per entry and
// KILFE19MaxKeyBytes the maximum accounted key bytes per key.
type KILFE19CacheConfig struct {
	KILFE19MaxEntries        int
	KILFE19MaxBytes          int
	KILFE19MaxValuesPerEntry int
	KILFE19MaxEntryBytes     int
	KILFE19MaxKeyBytes       int
}

// KILFE19CacheStats reports deterministic cache accounting. Hits and Misses
// count KILFE19Get lookups; Stores counts newly inserted entries; Refreshes
// counts identical same-key rewrites; Evictions counts deterministic LRU
// removals; Conflicts counts same-key writes with a different payload;
// Rejections counts writes rejected for malformed or oversized input. Entries
// and Bytes are the current bounded occupancy.
type KILFE19CacheStats struct {
	KILFE19Hits       int
	KILFE19Misses     int
	KILFE19Stores     int
	KILFE19Refreshes  int
	KILFE19Evictions  int
	KILFE19Conflicts  int
	KILFE19Rejections int
	KILFE19Entries    int
	KILFE19Bytes      int
}

// KILFE19cacheEntry is one stored entry. KILFE19bytes is the total accounted
// size (key plus payload) charged against KILFE19MaxBytes.
type KILFE19cacheEntry struct {
	KILFE19key     KILFE19CacheKey
	KILFE19payload KILFE19Payload
	KILFE19bytes   int
}

// KILFE19EvalCache is a narrow, bounded, in-memory memo cache for immutable
// FE evaluation results. It owns all mutable state; there is no package-level
// mutable state, clock, filesystem, network or model access. Eviction is
// deterministic LRU: reads and identical rewrites move an entry to the front,
// and a new write evicts from the back until both the entry and byte budgets
// are satisfied. A cache instance must not be used concurrently without
// external synchronisation.
type KILFE19EvalCache struct {
	KILFE19config     KILFE19CacheConfig
	KILFE19entries    map[KILFE19CacheKey]*list.Element
	KILFE19order      *list.List
	KILFE19bytes      int
	KILFE19hits       int
	KILFE19misses     int
	KILFE19stores     int
	KILFE19refreshes  int
	KILFE19evictions  int
	KILFE19conflicts  int
	KILFE19rejections int
}

// KILFE19validateConfig checks that every configured cap is positive.
func KILFE19validateConfig(cfg KILFE19CacheConfig) error {
	if cfg.KILFE19MaxEntries <= 0 {
		return fmt.Errorf("kilfe19: max entries must be positive")
	}
	if cfg.KILFE19MaxBytes <= 0 {
		return fmt.Errorf("kilfe19: max bytes must be positive")
	}
	if cfg.KILFE19MaxValuesPerEntry <= 0 {
		return fmt.Errorf("kilfe19: max values per entry must be positive")
	}
	if cfg.KILFE19MaxEntryBytes <= 0 {
		return fmt.Errorf("kilfe19: max entry bytes must be positive")
	}
	if cfg.KILFE19MaxKeyBytes <= 0 {
		return fmt.Errorf("kilfe19: max key bytes must be positive")
	}
	return nil
}

// KILFE19NewEvalCache constructs an empty bounded memo cache with the supplied
// configuration. No state is shared between instances.
func KILFE19NewEvalCache(cfg KILFE19CacheConfig) (*KILFE19EvalCache, error) {
	if err := KILFE19validateConfig(cfg); err != nil {
		return nil, err
	}
	return &KILFE19EvalCache{
		KILFE19config:  cfg,
		KILFE19entries: make(map[KILFE19CacheKey]*list.Element),
		KILFE19order:   list.New(),
	}, nil
}

// KILFE19validateKey validates a cache key and returns its accounted byte
// size (the sum of the exact bytes of every key field). Required fields must be
// non-empty after trimming but are retained verbatim for equality; control
// characters are rejected as malformed. Length checks avoid integer overflow.
func KILFE19validateKey(key KILFE19CacheKey, cfg KILFE19CacheConfig) (int, error) {
	fields := []struct {
		KILFE19name     string
		KILFE19value    string
		KILFE19required bool
	}{
		{"expr_hash", key.KILFE19ExprHash, true},
		{"dataset_manifest", key.KILFE19DatasetManifest, true},
		{"feature", key.KILFE19Feature, true},
		{"evaluator", key.KILFE19Evaluator, true},
		{"version", key.KILFE19Version, true},
		{"cohort", key.KILFE19Cohort, true},
		{"split", key.KILFE19Split, true},
		{"cutoff", key.KILFE19Cutoff, true},
		{"cost_identity", key.KILFE19CostIdentity, false},
		{"metric_identity", key.KILFE19MetricIdentity, false},
	}
	total := 0
	for _, field := range fields {
		if field.KILFE19required && strings.TrimSpace(field.KILFE19value) == "" {
			return 0, fmt.Errorf("kilfe19: key field %s is required", field.KILFE19name)
		}
		for i := 0; i < len(field.KILFE19value); i++ {
			b := field.KILFE19value[i]
			if b < 0x20 || b == 0x7f {
				return 0, fmt.Errorf("kilfe19: key field %s contains a control character", field.KILFE19name)
			}
		}
		if len(field.KILFE19value) > cfg.KILFE19MaxKeyBytes-total {
			return 0, fmt.Errorf("kilfe19: key exceeds max %d bytes", cfg.KILFE19MaxKeyBytes)
		}
		total += len(field.KILFE19value)
	}
	return total, nil
}

// KILFE19validatePayload rejects malformed, non-finite and oversized payloads
// and returns the accounted payload byte size (overhead plus values).
func KILFE19validatePayload(payload KILFE19Payload, cfg KILFE19CacheConfig) (int, error) {
	count := len(payload.KILFE19Values)
	if count == 0 {
		return 0, fmt.Errorf("kilfe19: payload values must not be empty")
	}
	if count > cfg.KILFE19MaxValuesPerEntry {
		return 0, fmt.Errorf("kilfe19: payload has %d values, max %d", count, cfg.KILFE19MaxValuesPerEntry)
	}
	if cfg.KILFE19MaxEntryBytes < KILFE19PayloadOverheadBytes {
		return 0, fmt.Errorf("kilfe19: max entry bytes %d is smaller than payload overhead", cfg.KILFE19MaxEntryBytes)
	}
	// Check the count against the byte budget before multiplying so the size
	// computation below cannot overflow.
	maxByBytes := (cfg.KILFE19MaxEntryBytes - KILFE19PayloadOverheadBytes) / KILFE19ValueBytes
	if count > maxByBytes {
		return 0, fmt.Errorf("kilfe19: payload exceeds max %d bytes", cfg.KILFE19MaxEntryBytes)
	}
	for i, value := range payload.KILFE19Values {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return 0, fmt.Errorf("kilfe19: payload value %d is not finite", i)
		}
	}
	if math.IsNaN(payload.KILFE19Metric) || math.IsInf(payload.KILFE19Metric, 0) {
		return 0, fmt.Errorf("kilfe19: payload metric is not finite")
	}
	if math.IsNaN(payload.KILFE19Cost) || math.IsInf(payload.KILFE19Cost, 0) {
		return 0, fmt.Errorf("kilfe19: payload cost is not finite")
	}
	return KILFE19PayloadOverheadBytes + count*KILFE19ValueBytes, nil
}

// KILFE19payloadEqual compares payloads bit-exactly (so -0.0 and +0.0 differ).
func KILFE19payloadEqual(a, b KILFE19Payload) bool {
	if len(a.KILFE19Values) != len(b.KILFE19Values) {
		return false
	}
	if math.Float64bits(a.KILFE19Metric) != math.Float64bits(b.KILFE19Metric) {
		return false
	}
	if math.Float64bits(a.KILFE19Cost) != math.Float64bits(b.KILFE19Cost) {
		return false
	}
	for i := range a.KILFE19Values {
		if math.Float64bits(a.KILFE19Values[i]) != math.Float64bits(b.KILFE19Values[i]) {
			return false
		}
	}
	return true
}

// KILFE19clonePayload returns a deep copy of a payload.
func KILFE19clonePayload(payload KILFE19Payload) KILFE19Payload {
	out := KILFE19Payload{
		KILFE19Metric: payload.KILFE19Metric,
		KILFE19Cost:   payload.KILFE19Cost,
	}
	if len(payload.KILFE19Values) > 0 {
		out.KILFE19Values = make([]float64, len(payload.KILFE19Values))
		copy(out.KILFE19Values, payload.KILFE19Values)
	}
	return out
}

// KILFE19Put stores an immutable payload under the exact key. The payload is
// validated (required key fields, finite values, entry/value/key/byte caps) and
// copied before storage. Writing an identical payload to an existing key is an
// idempotent refresh that moves the entry to the LRU front. Writing a different
// payload to an existing key is rejected as a conflict and leaves the existing
// entry untouched. A new entry evicts deterministic LRU entries until both the
// entry and byte budgets fit. Malformed or oversized writes never evict
// existing entries.
func (c *KILFE19EvalCache) KILFE19Put(key KILFE19CacheKey, payload KILFE19Payload) error {
	if c == nil || c.KILFE19order == nil || c.KILFE19entries == nil {
		return fmt.Errorf("kilfe19: cache is not initialized")
	}
	keyBytes, err := KILFE19validateKey(key, c.KILFE19config)
	if err != nil {
		c.KILFE19rejections++
		return err
	}
	payloadBytes, err := KILFE19validatePayload(payload, c.KILFE19config)
	if err != nil {
		c.KILFE19rejections++
		return err
	}
	if keyBytes > c.KILFE19config.KILFE19MaxBytes || payloadBytes > c.KILFE19config.KILFE19MaxBytes-keyBytes {
		c.KILFE19rejections++
		return fmt.Errorf("kilfe19: entry exceeds cache byte budget %d", c.KILFE19config.KILFE19MaxBytes)
	}
	entryBytes := keyBytes + payloadBytes

	if elem, ok := c.KILFE19entries[key]; ok {
		existing := elem.Value.(*KILFE19cacheEntry)
		if !KILFE19payloadEqual(existing.KILFE19payload, payload) {
			c.KILFE19conflicts++
			return fmt.Errorf("kilfe19: conflicting payload for existing key")
		}
		c.KILFE19order.MoveToFront(elem)
		c.KILFE19refreshes++
		return nil
	}

	for len(c.KILFE19entries) >= c.KILFE19config.KILFE19MaxEntries || c.KILFE19bytes > c.KILFE19config.KILFE19MaxBytes-entryBytes {
		oldest := c.KILFE19order.Back()
		if oldest == nil {
			c.KILFE19rejections++
			return fmt.Errorf("kilfe19: cannot fit entry within cache budgets")
		}
		entry := oldest.Value.(*KILFE19cacheEntry)
		c.KILFE19order.Remove(oldest)
		delete(c.KILFE19entries, entry.KILFE19key)
		c.KILFE19bytes -= entry.KILFE19bytes
		c.KILFE19evictions++
	}

	entry := &KILFE19cacheEntry{
		KILFE19key:     key,
		KILFE19payload: KILFE19clonePayload(payload),
		KILFE19bytes:   entryBytes,
	}
	elem := c.KILFE19order.PushFront(entry)
	c.KILFE19entries[key] = elem
	c.KILFE19bytes += entryBytes
	c.KILFE19stores++
	return nil
}

// KILFE19Get returns a deep copy of the stored payload on an exact key match.
// On a hit it updates deterministic LRU recency and increments the hit counter;
// on a miss it returns the zero payload, false and increments the miss counter.
// A changed cutoff, data manifest, split, expression hash or any other key
// identity is a miss: results are never reused across identities.
func (c *KILFE19EvalCache) KILFE19Get(key KILFE19CacheKey) (KILFE19Payload, bool) {
	if c == nil || c.KILFE19order == nil || c.KILFE19entries == nil {
		return KILFE19Payload{}, false
	}
	elem, ok := c.KILFE19entries[key]
	if !ok {
		c.KILFE19misses++
		return KILFE19Payload{}, false
	}
	entry := elem.Value.(*KILFE19cacheEntry)
	c.KILFE19order.MoveToFront(elem)
	c.KILFE19hits++
	return KILFE19clonePayload(entry.KILFE19payload), true
}

// KILFE19Stats returns a snapshot of deterministic accounting and occupancy.
func (c *KILFE19EvalCache) KILFE19Stats() KILFE19CacheStats {
	if c == nil {
		return KILFE19CacheStats{}
	}
	return KILFE19CacheStats{
		KILFE19Hits:       c.KILFE19hits,
		KILFE19Misses:     c.KILFE19misses,
		KILFE19Stores:     c.KILFE19stores,
		KILFE19Refreshes:  c.KILFE19refreshes,
		KILFE19Evictions:  c.KILFE19evictions,
		KILFE19Conflicts:  c.KILFE19conflicts,
		KILFE19Rejections: c.KILFE19rejections,
		KILFE19Entries:    len(c.KILFE19entries),
		KILFE19Bytes:      c.KILFE19bytes,
	}
}
