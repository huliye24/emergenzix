package ktb

import (
	"math"
	"reflect"
	"testing"
)

func TestKSL125ResourceCoverage(t *testing.T) {
	k := HealthKey{"ktb", "test_storage"}
	g := HealthKey{"worker", "gpu"}
	l := map[HealthKey]HealthLimit{k: {100, 8000, 9000}, g: {math.MaxInt64, 1, 10000}}
	x := HealthSample{k, "storage-1", 10, 0, 100}
	y := HealthSample{g, "gpu-1", 10, math.MaxInt64, math.MaxInt64}
	for _, row := range []struct {
		used                   int64
		normal, warn, critical int
	}{{0, 1, 0, 1}, {79, 1, 0, 1}, {80, 0, 1, 1}, {89, 0, 1, 1}, {90, 0, 0, 2}, {100, 0, 0, 2}} {
		x.Used = row.used
		a, ok := ResourceHealth(l, []HealthSample{x, y}, 10, 0)
		b, ok2 := ResourceHealth(l, []HealthSample{y, x}, 10, 0)
		if !ok || !ok2 || a.Expected != 2 || a.Observed != 2 || a.Unknown != 0 || a.Normal != row.normal || a.Warn != row.warn || a.Critical != row.critical || !reflect.DeepEqual(a, b) {
			t.Fatalf("used=%d a=%+v b=%+v", row.used, a, b)
		}
	}
}
func TestKSL125UnknownAndMalformed(t *testing.T) {
	k := HealthKey{"ktb", "disk"}
	l := map[HealthKey]HealthLimit{k: {100, 8000, 9000}}
	for _, row := range []struct {
		name, id, reason string
		at, used, total  int64
		ok               bool
	}{
		{"blank", "   ", "MISSING_SOURCE", 10, 0, 100, true},
		{"missing-time", "a", "MISSING_TIME", 0, 0, 100, true},
		{"stale", "a", "STALE", 7, 0, 100, true},
		{"future", "a", "FUTURE", 11, 0, 100, true},
		{"future-malformed-payload", "a", "FUTURE", 11, -1, -1, true},
		{"zero-capacity", "a", "MISSING_CAPACITY", 10, 0, 0, true},
		{"changed-capacity", "a", "CAPACITY_MISMATCH", 10, 0, 90, true},
		{"negative", "a", "", 10, -1, 100, false},
		{"used-over-total", "a", "", 10, 101, 100, false},
		{"positive-zero-capacity", "a", "", 10, 1, 0, false},
		{"path-id", "a/b", "", 10, 0, 100, false},
	} {
		t.Run(row.name, func(t *testing.T) {
			r, ok := ResourceHealth(l, []HealthSample{{k, row.id, row.at, row.used, row.total}}, 10, 2)
			if ok != row.ok {
				t.Fatalf("got ok=%v report=%+v", ok, r)
			}
			if ok && (r.Observed != 0 || r.Expected != 1 || r.Unknown != 1 || r.Reasons[k] != row.reason) {
				t.Fatal(r)
			}
			if !ok && !reflect.DeepEqual(r, HealthRollup{}) {
				t.Fatal("invalid partial report")
			}
		})
	}
	r, ok := ResourceHealth(l, nil, 10, 2)
	if !ok || r.Expected != 1 || r.Unknown != 1 || r.Reasons[k] != "MISSING_SAMPLE" {
		t.Fatal(r)
	}
}
func TestKSL125RejectDuplicatesLimitsAndCheckUnits(t *testing.T) {
	k := HealthKey{"ktb", "disk"}
	q := HealthKey{"worker", "queue"}
	l := map[HealthKey]HealthLimit{k: {100, 7500, 9000}, q: {7, 5000, 9000}}
	a := HealthSample{k, "id", 2, 10, 100}
	b := HealthSample{q, "id2", 2, 4, 7}
	for _, ss := range [][]HealthSample{{a, a}, {a, {q, "id", 2, 4, 7}}, {a, {HealthKey{"worker", "test_storage"}, "x", 2, 1, 7}}} {
		if _, ok := ResourceHealth(l, ss, 2, 0); ok {
			t.Fatal("accepted incompatible or duplicate sample")
		}
	}
	before := []HealthSample{a, b}
	input := append([]HealthSample(nil), before...)
	got, ok := ResourceHealth(l, input, 2, 0)
	if !ok || got.Warn != 1 || got.Normal != 1 || !reflect.DeepEqual(before, input) {
		t.Fatal(got)
	}
	for _, lim := range []HealthLimit{{0, 1, 2}, {100, 0, 2}, {100, 2, 2}, {100, 2, 10001}} {
		if _, ok := ResourceHealth(map[HealthKey]HealthLimit{k: lim}, nil, 2, 0); ok {
			t.Fatal("invalid limit")
		}
	}
}
func TestKSL125ThresholdExactReference(t *testing.T) {
	for _, total := range []int64{1, 7, 99, 10000, math.MaxInt64} {
		for _, bp := range []int64{1, 3500, 9999, 10000} {
			u := ksl125Threshold(total, bp)
			if u <= 0 || u > total {
				t.Fatal(total, bp, u)
			}
			// With a valid integer threshold, at u must reach and u-1 must not.
			k := HealthKey{"ktb", "disk"}
			if bp == 10000 {
				continue
			}
			l := map[HealthKey]HealthLimit{k: {total, bp, 10000}}
			r, ok := ResourceHealth(l, []HealthSample{{k, "a", 1, u - 1, total}}, 1, 0)
			if !ok || r.Normal != 1 {
				t.Fatal(total, bp, u, r)
			}
			r, ok = ResourceHealth(l, []HealthSample{{k, "a", 1, u, total}}, 1, 0)
			if !ok || r.Normal != 0 || r.Observed != 1 {
				t.Fatal(r)
			}
		}
	}
}
func TestKSL125OriginalCounterexamples(t *testing.T) {
	k := HealthKey{"ktb", "test_storage"}
	if r, ok := ResourceHealth(map[HealthKey]HealthLimit{k: {100, 8000, 9000}}, []HealthSample{{k, "a", 10, 0, 100}}, 10, 0); !ok || r.Observed != 1 {
		t.Errorf("test storage unsupported: %+v", r)
	}
	k = HealthKey{"ktb", "disk"}
	if r, ok := ResourceHealth(map[HealthKey]HealthLimit{k: {100, 8000, 9000}}, []HealthSample{{k, "   ", 10, 0, 100}}, 10, 0); !ok || r.Unknown != 1 {
		t.Errorf("whitespace source treated as observed: %+v", r)
	}
}
