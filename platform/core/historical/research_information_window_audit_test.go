package historical

import (
	"math"
	"testing"
)

func makeSample(id string, a, d, l int64) Sample {
	return Sample{ID: id, Availability: a, Decision: d, Label: l}
}

func TestAuditValidRollingOrigin(t *testing.T) {
	fit := int64(1000)
	trainIDs := map[string]struct{}{"a": {}, "b": {}, "c": {}}
	testIDs := map[string]struct{}{"x": {}, "y": {}}
	samples := []Sample{
		makeSample("a", 500, 800, 900),
		makeSample("b", 0, 1, 100),
		makeSample("c", 100, 200, 500),
		makeSample("x", 1500, 1600, 0),
		makeSample("y", 1700, 1800, 0),
	}
	v := Audit(samples, fit, 1000, 2000, 100, trainIDs, testIDs)
	if len(v) != 0 {
		t.Fatalf("expected no violations, got %v", v)
	}
}

func TestAuditDuplicateIDs(t *testing.T) {
	fit := int64(1000)
	trainIDs := map[string]struct{}{"a": {}, "b": {}}
	testIDs := map[string]struct{}{"x": {}, "y": {}}
	samples := []Sample{
		makeSample("a", 500, 800, 900),
		makeSample("a", 300, 700, 800), // duplicate
		makeSample("x", 1500, 1600, 0),
	}
	v := Audit(samples, fit, 1000, 2000, 100, trainIDs, testIDs)
	if len(v) != 1 || v[0].Code != 3 {
		t.Fatalf("expected duplicate violation, got %v", v)
	}
}

func TestAuditIDDisjointViolation(t *testing.T) {
	fit := int64(1000)
	trainIDs := map[string]struct{}{"a": {}, "b": {}}
	testIDs := map[string]struct{}{"a": {}, "x": {}}
	samples := []Sample{
		makeSample("a", 500, 800, 900),
		makeSample("x", 1500, 1600, 0),
	}
	v := Audit(samples, fit, 1000, 2000, 100, trainIDs, testIDs)
	if len(v) != 3 || v[0].Code != 4 || v[1].Code != 5 || v[2].Code != 7 {
		t.Fatalf("expected disjoint violation, got %v", v)
	}
}

func TestAuditMissingMetadata(t *testing.T) {
	fit := int64(1000)
	trainIDs := map[string]struct{}{"a": {}, "b": {}}
	testIDs := map[string]struct{}{"x": {}, "y": {}}
	samples := []Sample{
		makeSample("a", 500, 800, 900),
		makeSample("unknown", 500, 800, 900),
	}
	v := Audit(samples, fit, 1000, 2000, 100, trainIDs, testIDs)
	if len(v) != 1 || v[0].Code != 1 {
		t.Fatalf("expected missing metadata violation, got %v", v)
	}
}

func TestAuditEmbargoViolation(t *testing.T) {
	fit := int64(1000)
	trainIDs := map[string]struct{}{"a": {}}
	testIDs := map[string]struct{}{"x": {}}
	samples := []Sample{makeSample("x", 1500, 1600, 0)}
	// embargo equal to difference between decision and cutoff
	v := Audit(samples, fit, 1000, 2000, 600, trainIDs, testIDs)
	if len(v) != 1 || v[0].Code != 5 {
		t.Fatalf("expected embargo violation, got %v", v)
	}
}

func TestAuditOverflowViolation(t *testing.T) {
	fit := int64(math.MaxInt64 - 10)
	trainIDs := map[string]struct{}{"a": {}}
	testIDs := map[string]struct{}{"x": {}}
	samples := []Sample{makeSample("x", 1500, 1600, 0)}
	v := Audit(samples, fit, 1000, 2000, 20, trainIDs, testIDs)
	if len(v) != 1 || v[0].Code != 6 {
		t.Fatalf("expected overflow violation, got %v", v)
	}
}

func TestAuditTimeOrderingViolation(t *testing.T) {
	fit := int64(1000)
	trainIDs := map[string]struct{}{"a": {}}
	testIDs := map[string]struct{}{"x": {}}
	samples := []Sample{makeSample("a", 900, 800, 950)}
	v := Audit(samples, fit, 1000, 2000, 100, trainIDs, testIDs)
	if len(v) != 1 || v[0].Code != 2 {
		t.Fatalf("expected time ordering violation, got %v", v)
	}
}

func TestAuditShuffleInvariance(t *testing.T) {
	fit := int64(1000)
	trainIDs := map[string]struct{}{"a": {}, "b": {}}
	testIDs := map[string]struct{}{"x": {}, "y": {}}
	samples := []Sample{
		makeSample("a", 500, 800, 900),
		makeSample("b", 0, 1, 100),
		makeSample("x", 1500, 1600, 0),
		makeSample("y", 1700, 1800, 0),
	}
	v1 := Audit(samples, fit, 1000, 2000, 100, trainIDs, testIDs)
	// Shuffle
	samplesShuffled := []Sample{samples[3], samples[0], samples[2], samples[1]}
	v2 := Audit(samplesShuffled, fit, 1000, 2000, 100, trainIDs, testIDs)
	if len(v1) != len(v2) {
		t.Fatalf("violation count differs after shuffle: %v vs %v", v1, v2)
	}
	for i, v := range v1 {
		if v != v2[i] {
			t.Fatalf("violation mismatch after shuffle at %d: %v vs %v", i, v1, v2)
		}
	}
}
