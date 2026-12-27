package strategy

import (
	"math"
	"reflect"
	"strings"
	"testing"
)

// KILFE19TestConfig returns a bounded, generous test configuration.
func KILFE19TestConfig() KILFE19CacheConfig {
	return KILFE19CacheConfig{
		KILFE19MaxEntries:        16,
		KILFE19MaxBytes:          4096,
		KILFE19MaxValuesPerEntry: 8,
		KILFE19MaxEntryBytes:     128,
		KILFE19MaxKeyBytes:       256,
	}
}

// KILFE19TestKey is the baseline exact cache key.
func KILFE19TestKey() KILFE19CacheKey {
	return KILFE19CacheKey{
		KILFE19ExprHash:        "sha256:expr-a",
		KILFE19DatasetManifest: "manifest-001",
		KILFE19Feature:         "ret_1",
		KILFE19Evaluator:       "fe.eval.v1",
		KILFE19Version:         "v1",
		KILFE19Cohort:          "cohort-a",
		KILFE19Split:           "train",
		KILFE19Cutoff:          "2026-12-01T00:00:00Z",
		KILFE19CostIdentity:    "cost.v1",
		KILFE19MetricIdentity:  "sharpe",
	}
}

// KILFE19TestKeyWithExpr returns the baseline key with a different expression
// hash.
func KILFE19TestKeyWithExpr(exprHash string) KILFE19CacheKey {
	key := KILFE19TestKey()
	key.KILFE19ExprHash = exprHash
	return key
}

// KILFE19TestPayload builds a payload for tests.
func KILFE19TestPayload(values []float64, metric, cost float64) KILFE19Payload {
	return KILFE19Payload{
		KILFE19Values: values,
		KILFE19Metric: metric,
		KILFE19Cost:   cost,
	}
}

// KILFE19TestEntryBytes computes the accounted key+payload bytes of one entry.
func KILFE19TestEntryBytes(t *testing.T, key KILFE19CacheKey, payload KILFE19Payload, cfg KILFE19CacheConfig) int {
	t.Helper()
	keyBytes, err := KILFE19validateKey(key, cfg)
	if err != nil {
		t.Fatalf("test key invalid: %v", err)
	}
	payloadBytes, err := KILFE19validatePayload(payload, cfg)
	if err != nil {
		t.Fatalf("test payload invalid: %v", err)
	}
	return keyBytes + payloadBytes
}

// TestKILFE19KeyDimensionsNeverReused verifies that every key dimension is
// exact and that stale or future cutoffs, different data manifests, splits and
// other identities always miss.
func TestKILFE19KeyDimensionsNeverReused(t *testing.T) {
	cfg := KILFE19TestConfig()
	cache, err := KILFE19NewEvalCache(cfg)
	if err != nil {
		t.Fatalf("new cache: %v", err)
	}
	key := KILFE19TestKey()
	payload := KILFE19TestPayload([]float64{1.5, -2.5}, 0.75, 0.01)
	if err := cache.KILFE19Put(key, payload); err != nil {
		t.Fatalf("put baseline: %v", err)
	}
	if _, ok := cache.KILFE19Get(key); !ok {
		t.Fatalf("baseline key should hit")
	}
	mutations := []struct {
		KILFE19name   string
		KILFE19mutate func(KILFE19CacheKey) KILFE19CacheKey
	}{
		{"expr_hash", func(k KILFE19CacheKey) KILFE19CacheKey { k.KILFE19ExprHash = "sha256:expr-b"; return k }},
		{"dataset_manifest", func(k KILFE19CacheKey) KILFE19CacheKey { k.KILFE19DatasetManifest = "manifest-002"; return k }},
		{"feature", func(k KILFE19CacheKey) KILFE19CacheKey { k.KILFE19Feature = "ret_2"; return k }},
		{"evaluator", func(k KILFE19CacheKey) KILFE19CacheKey { k.KILFE19Evaluator = "fe.eval.v2"; return k }},
		{"version", func(k KILFE19CacheKey) KILFE19CacheKey { k.KILFE19Version = "v2"; return k }},
		{"cohort", func(k KILFE19CacheKey) KILFE19CacheKey { k.KILFE19Cohort = "cohort-b"; return k }},
		{"split", func(k KILFE19CacheKey) KILFE19CacheKey { k.KILFE19Split = "test"; return k }},
		{"cutoff_stale", func(k KILFE19CacheKey) KILFE19CacheKey { k.KILFE19Cutoff = "2026-11-30T00:00:00Z"; return k }},
		{"cutoff_future", func(k KILFE19CacheKey) KILFE19CacheKey { k.KILFE19Cutoff = "2026-12-02T00:00:00Z"; return k }},
		{"cost_identity", func(k KILFE19CacheKey) KILFE19CacheKey { k.KILFE19CostIdentity = "cost.v2"; return k }},
		{"metric_identity", func(k KILFE19CacheKey) KILFE19CacheKey { k.KILFE19MetricIdentity = "sortino"; return k }},
	}
	for _, tc := range mutations {
		t.Run(tc.KILFE19name, func(t *testing.T) {
			mutated := tc.KILFE19mutate(key)
			if mutated == key {
				t.Fatalf("mutation did not change the key")
			}
			if got, ok := cache.KILFE19Get(mutated); ok {
				t.Fatalf("unexpected reuse across %s: %v", tc.KILFE19name, got.KILFE19Values)
			}
		})
	}
	stats := cache.KILFE19Stats()
	if stats.KILFE19Hits != 1 || stats.KILFE19Misses != len(mutations) {
		t.Fatalf("unexpected hit/miss accounting: %+v", stats)
	}
	if stats.KILFE19Entries != 1 || stats.KILFE19Stores != 1 {
		t.Fatalf("unexpected occupancy after misses: %+v", stats)
	}
}

// TestKILFE19ImmutableCopies verifies deep copies on store and read. Callers
// cannot mutate cached data through input or returned slices.
func TestKILFE19ImmutableCopies(t *testing.T) {
	cfg := KILFE19TestConfig()
	cache, err := KILFE19NewEvalCache(cfg)
	if err != nil {
		t.Fatalf("new cache: %v", err)
	}
	key := KILFE19TestKey()
	values := []float64{1.25, -2.5, 0}
	payload := KILFE19TestPayload(values, 0.75, 0.02)
	if err := cache.KILFE19Put(key, payload); err != nil {
		t.Fatalf("put: %v", err)
	}
	// Mutating the caller's slice after the put must not affect the cache.
	values[0] = 99
	got, ok := cache.KILFE19Get(key)
	if !ok {
		t.Fatalf("expected hit")
	}
	want := []float64{1.25, -2.5, 0}
	if !reflect.DeepEqual(got.KILFE19Values, want) || got.KILFE19Metric != 0.75 || got.KILFE19Cost != 0.02 {
		t.Fatalf("stored payload was aliased by caller slice: %+v", got)
	}
	// Mutating the returned slice must not affect subsequent reads.
	got.KILFE19Values[1] = -99
	got.KILFE19Metric = 42
	got.KILFE19Cost = 42
	got2, ok := cache.KILFE19Get(key)
	if !ok {
		t.Fatalf("expected second hit")
	}
	if !reflect.DeepEqual(got2.KILFE19Values, want) || got2.KILFE19Metric != 0.75 || got2.KILFE19Cost != 0.02 {
		t.Fatalf("returned payload was aliased to cache storage: %+v", got2)
	}
	stats := cache.KILFE19Stats()
	if stats.KILFE19Entries != 1 || stats.KILFE19Bytes != KILFE19TestEntryBytes(t, key, payload, cfg) {
		t.Fatalf("unexpected occupancy: %+v", stats)
	}
	if stats.KILFE19Hits != 2 || stats.KILFE19Misses != 0 || stats.KILFE19Stores != 1 {
		t.Fatalf("unexpected accounting: %+v", stats)
	}
}

// TestKILFE19RejectsConflictsAndMalformedInputs verifies same-key conflict
// rejection, malformed/non-finite/oversized payload rejection and rejection
// accounting without touching existing entries.
func TestKILFE19RejectsConflictsAndMalformedInputs(t *testing.T) {
	t.Run("conflicts", func(t *testing.T) {
		cfg := KILFE19TestConfig()
		cache, err := KILFE19NewEvalCache(cfg)
		if err != nil {
			t.Fatalf("new cache: %v", err)
		}
		key := KILFE19TestKey()
		base := KILFE19TestPayload([]float64{1, 2}, 0.5, 0.1)
		if err := cache.KILFE19Put(key, base); err != nil {
			t.Fatalf("put base: %v", err)
		}
		if err := cache.KILFE19Put(key, KILFE19TestPayload([]float64{1, 3}, 0.5, 0.1)); err == nil {
			t.Fatalf("expected conflict on different values")
		}
		if err := cache.KILFE19Put(key, KILFE19TestPayload([]float64{1, 2}, 0.6, 0.1)); err == nil {
			t.Fatalf("expected conflict on different metric")
		}
		zeroKey := KILFE19TestKeyWithExpr("sha256:zero")
		if err := cache.KILFE19Put(zeroKey, KILFE19TestPayload([]float64{0}, 0, 0)); err != nil {
			t.Fatalf("put zero key: %v", err)
		}
		if err := cache.KILFE19Put(zeroKey, KILFE19TestPayload([]float64{0}, math.Copysign(0, -1), 0)); err == nil {
			t.Fatalf("expected conflict between +0.0 and -0.0 metric bits")
		}
		got, ok := cache.KILFE19Get(key)
		if !ok || !reflect.DeepEqual(got, base) {
			t.Fatalf("conflicting write changed the stored payload: %+v ok=%v", got, ok)
		}
		bytesBefore := cache.KILFE19Stats().KILFE19Bytes
		if err := cache.KILFE19Put(key, KILFE19TestPayload([]float64{1, 2}, 0.5, 0.1)); err != nil {
			t.Fatalf("identical rewrite should be allowed: %v", err)
		}
		stats := cache.KILFE19Stats()
		if stats.KILFE19Conflicts != 3 || stats.KILFE19Refreshes != 1 {
			t.Fatalf("unexpected conflict/refresh accounting: %+v", stats)
		}
		if stats.KILFE19Entries != 2 || stats.KILFE19Stores != 2 || stats.KILFE19Bytes != bytesBefore {
			t.Fatalf("identical rewrite changed occupancy: %+v", stats)
		}
	})

	t.Run("malformed", func(t *testing.T) {
		cfg := KILFE19TestConfig()
		cfg.KILFE19MaxValuesPerEntry = 8
		cfg.KILFE19MaxEntryBytes = 64
		cfg.KILFE19MaxKeyBytes = 128
		cache, err := KILFE19NewEvalCache(cfg)
		if err != nil {
			t.Fatalf("new cache: %v", err)
		}
		key := KILFE19TestKey()
		longKey := key
		longKey.KILFE19ExprHash = strings.Repeat("x", 200)
		emptyKey := key
		emptyKey.KILFE19ExprHash = "   "
		controlKey := key
		controlKey.KILFE19Split = "train\n"
		cases := []struct {
			KILFE19name    string
			KILFE19key     KILFE19CacheKey
			KILFE19payload KILFE19Payload
			KILFE19want    string
		}{
			{"empty_values", key, KILFE19TestPayload(nil, 0, 0), "empty"},
			{"too_many_values", key, KILFE19TestPayload([]float64{1, 2, 3, 4, 5, 6, 7, 8, 9}, 0, 0), "max 8"},
			{"payload_bytes", key, KILFE19TestPayload([]float64{1, 2, 3, 4, 5, 6, 7}, 0, 0), "exceeds"},
			{"nan_value", key, KILFE19TestPayload([]float64{math.NaN()}, 0, 0), "finite"},
			{"inf_value", key, KILFE19TestPayload([]float64{math.Inf(1)}, 0, 0), "finite"},
			{"nan_metric", key, KILFE19TestPayload([]float64{1}, math.NaN(), 0), "finite"},
			{"inf_cost", key, KILFE19TestPayload([]float64{1}, 0, math.Inf(-1)), "finite"},
			{"missing_expr_hash", emptyKey, KILFE19TestPayload([]float64{1}, 0, 0), "required"},
			{"control_char", controlKey, KILFE19TestPayload([]float64{1}, 0, 0), "control"},
			{"key_too_long", longKey, KILFE19TestPayload([]float64{1}, 0, 0), "key exceeds"},
		}
		for _, tc := range cases {
			t.Run(tc.KILFE19name, func(t *testing.T) {
				if err := cache.KILFE19Put(tc.KILFE19key, tc.KILFE19payload); err == nil {
					t.Fatalf("expected error containing %q", tc.KILFE19want)
				} else if !strings.Contains(strings.ToLower(err.Error()), strings.ToLower(tc.KILFE19want)) {
					t.Fatalf("error %q does not contain %q", err.Error(), tc.KILFE19want)
				}
			})
		}
		stats := cache.KILFE19Stats()
		if stats.KILFE19Entries != 0 || stats.KILFE19Bytes != 0 || stats.KILFE19Stores != 0 || stats.KILFE19Rejections != len(cases) {
			t.Fatalf("unexpected state after rejected writes: %+v", stats)
		}
	})

	t.Run("entry_over_total_budget", func(t *testing.T) {
		cfg := KILFE19TestConfig()
		cfg.KILFE19MaxBytes = 50
		cache, err := KILFE19NewEvalCache(cfg)
		if err != nil {
			t.Fatalf("new cache: %v", err)
		}
		if err := cache.KILFE19Put(KILFE19TestKey(), KILFE19TestPayload([]float64{1}, 0, 0)); err == nil {
			t.Fatalf("expected oversized entry to be rejected")
		}
		stats := cache.KILFE19Stats()
		if stats.KILFE19Entries != 0 || stats.KILFE19Bytes != 0 || stats.KILFE19Rejections != 1 {
			t.Fatalf("unexpected state: %+v", stats)
		}
	})
}

// TestKILFE19ExactCapacityAndEviction verifies exact entry and byte capacity,
// deterministic LRU eviction and rejection without evicting existing entries.
func TestKILFE19ExactCapacityAndEviction(t *testing.T) {
	baseCfg := KILFE19TestConfig()
	keyA := KILFE19TestKeyWithExpr("sha256:a")
	keyB := KILFE19TestKeyWithExpr("sha256:b")
	keyC := KILFE19TestKeyWithExpr("sha256:c")
	keyD := KILFE19TestKeyWithExpr("sha256:d")
	payload := KILFE19TestPayload([]float64{1}, 0.5, 0.1)
	entryBytes := KILFE19TestEntryBytes(t, keyA, payload, baseCfg)

	t.Run("entry_capacity", func(t *testing.T) {
		cfg := baseCfg
		cfg.KILFE19MaxEntries = 2
		cache, err := KILFE19NewEvalCache(cfg)
		if err != nil {
			t.Fatalf("new cache: %v", err)
		}
		if err := cache.KILFE19Put(keyA, payload); err != nil {
			t.Fatalf("put A: %v", err)
		}
		if err := cache.KILFE19Put(keyB, payload); err != nil {
			t.Fatalf("put B: %v", err)
		}
		stats := cache.KILFE19Stats()
		if stats.KILFE19Entries != 2 || stats.KILFE19Bytes != 2*entryBytes {
			t.Fatalf("expected exact capacity fill, got %+v", stats)
		}
		if err := cache.KILFE19Put(keyC, payload); err != nil {
			t.Fatalf("put C: %v", err)
		}
		stats = cache.KILFE19Stats()
		if stats.KILFE19Entries != 2 || stats.KILFE19Evictions != 1 || stats.KILFE19Stores != 3 {
			t.Fatalf("expected one eviction at capacity, got %+v", stats)
		}
		if _, ok := cache.KILFE19Get(keyA); ok {
			t.Fatalf("oldest entry A should have been evicted")
		}
		if _, ok := cache.KILFE19Get(keyB); !ok {
			t.Fatalf("entry B should remain")
		}
		if _, ok := cache.KILFE19Get(keyC); !ok {
			t.Fatalf("entry C should remain")
		}
	})

	t.Run("lru_refresh", func(t *testing.T) {
		cfg := baseCfg
		cfg.KILFE19MaxEntries = 2
		cache, err := KILFE19NewEvalCache(cfg)
		if err != nil {
			t.Fatalf("new cache: %v", err)
		}
		if err := cache.KILFE19Put(keyA, payload); err != nil {
			t.Fatalf("put A: %v", err)
		}
		if err := cache.KILFE19Put(keyB, payload); err != nil {
			t.Fatalf("put B: %v", err)
		}
		if _, ok := cache.KILFE19Get(keyA); !ok {
			t.Fatalf("expected hit on A")
		}
		if err := cache.KILFE19Put(keyC, payload); err != nil {
			t.Fatalf("put C: %v", err)
		}
		if _, ok := cache.KILFE19Get(keyB); ok {
			t.Fatalf("least recently used entry B should have been evicted")
		}
		if _, ok := cache.KILFE19Get(keyA); !ok {
			t.Fatalf("recently used entry A should remain")
		}
	})

	t.Run("byte_capacity", func(t *testing.T) {
		cfg := baseCfg
		cfg.KILFE19MaxEntries = 10
		cfg.KILFE19MaxBytes = 2 * entryBytes
		cache, err := KILFE19NewEvalCache(cfg)
		if err != nil {
			t.Fatalf("new cache: %v", err)
		}
		if err := cache.KILFE19Put(keyA, payload); err != nil {
			t.Fatalf("put A: %v", err)
		}
		if err := cache.KILFE19Put(keyB, payload); err != nil {
			t.Fatalf("put B: %v", err)
		}
		stats := cache.KILFE19Stats()
		if stats.KILFE19Bytes != cfg.KILFE19MaxBytes || stats.KILFE19Entries != 2 {
			t.Fatalf("expected exact byte capacity fill, got %+v", stats)
		}
		if err := cache.KILFE19Put(keyC, payload); err != nil {
			t.Fatalf("put C: %v", err)
		}
		stats = cache.KILFE19Stats()
		if stats.KILFE19Bytes != cfg.KILFE19MaxBytes || stats.KILFE19Entries != 2 || stats.KILFE19Evictions != 1 {
			t.Fatalf("expected byte-budget eviction, got %+v", stats)
		}
		if stats.KILFE19Bytes > cfg.KILFE19MaxBytes {
			t.Fatalf("byte budget exceeded: %d > %d", stats.KILFE19Bytes, cfg.KILFE19MaxBytes)
		}
		if _, ok := cache.KILFE19Get(keyA); ok {
			t.Fatalf("oldest entry A should have been evicted by the byte budget")
		}
	})

	t.Run("oversized_rejected_without_eviction", func(t *testing.T) {
		cfg := baseCfg
		cfg.KILFE19MaxEntries = 2
		cfg.KILFE19MaxBytes = 2 * entryBytes
		cache, err := KILFE19NewEvalCache(cfg)
		if err != nil {
			t.Fatalf("new cache: %v", err)
		}
		if err := cache.KILFE19Put(keyA, payload); err != nil {
			t.Fatalf("put A: %v", err)
		}
		if err := cache.KILFE19Put(keyB, payload); err != nil {
			t.Fatalf("put B: %v", err)
		}
		oversized := KILFE19TestPayload([]float64{1, 2, 3, 4, 5, 6, 7, 8, 9}, 0.5, 0.1)
		if err := cache.KILFE19Put(keyC, oversized); err == nil {
			t.Fatalf("expected oversized payload rejection")
		}
		stats := cache.KILFE19Stats()
		if stats.KILFE19Entries != 2 || stats.KILFE19Evictions != 0 || stats.KILFE19Stores != 2 || stats.KILFE19Rejections != 1 {
			t.Fatalf("rejected write must not evict: %+v", stats)
		}
		if _, ok := cache.KILFE19Get(keyA); !ok {
			t.Fatalf("entry A must remain after rejected write")
		}
		if _, ok := cache.KILFE19Get(keyB); !ok {
			t.Fatalf("entry B must remain after rejected write")
		}
	})

	_ = keyD
}

// TestKILFE19DeterministicReplay replays the same operation sequence on two
// independent caches and verifies identical accounting, evictions and results.
func TestKILFE19DeterministicReplay(t *testing.T) {
	cfg := KILFE19TestConfig()
	cfg.KILFE19MaxEntries = 3
	keyA := KILFE19TestKeyWithExpr("sha256:a")
	keyB := KILFE19TestKeyWithExpr("sha256:b")
	keyC := KILFE19TestKeyWithExpr("sha256:c")
	keyD := KILFE19TestKeyWithExpr("sha256:d")
	p1 := KILFE19TestPayload([]float64{1}, 0.1, 0.01)
	p2 := KILFE19TestPayload([]float64{2}, 0.2, 0.02)
	p3 := KILFE19TestPayload([]float64{3}, 0.3, 0.03)

	KILFE19runReplay := func() ([]KILFE19CacheStats, []bool) {
		cache, err := KILFE19NewEvalCache(cfg)
		if err != nil {
			t.Fatalf("new cache: %v", err)
		}
		stats := make([]KILFE19CacheStats, 0, 10)
		hits := make([]bool, 0, 5)
		KILFE19record := func() {
			stats = append(stats, cache.KILFE19Stats())
		}
		if err := cache.KILFE19Put(keyA, p1); err != nil {
			t.Fatalf("put A: %v", err)
		}
		KILFE19record()
		if err := cache.KILFE19Put(keyB, p2); err != nil {
			t.Fatalf("put B: %v", err)
		}
		KILFE19record()
		if err := cache.KILFE19Put(keyA, p1); err != nil {
			t.Fatalf("refresh A: %v", err)
		}
		KILFE19record()
		_, okB := cache.KILFE19Get(keyB)
		hits = append(hits, okB)
		KILFE19record()
		if err := cache.KILFE19Put(keyC, p3); err != nil {
			t.Fatalf("put C: %v", err)
		}
		KILFE19record()
		_, okA := cache.KILFE19Get(keyA)
		hits = append(hits, okA)
		KILFE19record()
		if err := cache.KILFE19Put(keyD, p1); err != nil {
			t.Fatalf("put D: %v", err)
		}
		KILFE19record()
		if err := cache.KILFE19Put(keyD, p2); err == nil {
			t.Fatalf("expected conflict on existing key D")
		}
		KILFE19record()
		gotD, okD := cache.KILFE19Get(keyD)
		if okD && !reflect.DeepEqual(gotD, p1) {
			t.Fatalf("conflicting write changed D: %+v", gotD)
		}
		hits = append(hits, okD)
		KILFE19record()
		_, okB2 := cache.KILFE19Get(keyB)
		hits = append(hits, okB2)
		KILFE19record()
		_, okC := cache.KILFE19Get(keyC)
		hits = append(hits, okC)
		KILFE19record()
		return stats, hits
	}

	stats1, hits1 := KILFE19runReplay()
	stats2, hits2 := KILFE19runReplay()
	if !reflect.DeepEqual(stats1, stats2) {
		t.Fatalf("replay accounting diverged:\n%+v\n%+v", stats1, stats2)
	}
	if !reflect.DeepEqual(hits1, hits2) {
		t.Fatalf("replay lookup results diverged: %v vs %v", hits1, hits2)
	}
	// Exact expected final state with MaxEntries=3: stores A,B,C,D; refresh A;
	// B hit, A hit after C inserted, B evicted by D, D hit, B miss, C hit.
	wantHits := []bool{true, true, true, false, true}
	if !reflect.DeepEqual(hits1, wantHits) {
		t.Fatalf("unexpected replay hit sequence: got %v want %v", hits1, wantHits)
	}
	final := stats1[len(stats1)-1]
	if final.KILFE19Entries != 3 || final.KILFE19Evictions != 1 || final.KILFE19Conflicts != 1 || final.KILFE19Stores != 4 || final.KILFE19Refreshes != 1 || final.KILFE19Hits != 4 || final.KILFE19Misses != 1 {
		t.Fatalf("unexpected final replay accounting: %+v", final)
	}
}
