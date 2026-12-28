package historical

import (
	"math"
	"testing"
)

func T900x155makeSample(id string, a, d, l int64) T900x155Sample {
	return T900x155Sample{ID: id, Availability: a, Decision: d, Label: l}
}

func TestT900x155AuditValidRollingOrigin(t *testing.T) {
	fit := int64(1000)
	trainIDs := map[string]struct{}{"a": {}, "b": {}, "c": {}}
	testIDs := map[string]struct{}{"x": {}, "y": {}}
	samples := []T900x155Sample{
		T900x155makeSample("a", 500, 800, 900),
		T900x155makeSample("b", 0, 1, 100),
		T900x155makeSample("c", 100, 200, 500),
		T900x155makeSample("x", 1500, 1600, 0),
		T900x155makeSample("y", 1700, 1800, 0),
	}
	v := T900x155Audit(samples, fit, 1000, 2000, 100, trainIDs, testIDs)
	if len(v) != 0 {
		t.Fatalf("expected no violations, got %v", v)
	}
}

func TestT900x155AuditDuplicateIDs(t *testing.T) {
	fit := int64(1000)
	trainIDs := map[string]struct{}{"a": {}, "b": {}}
	testIDs := map[string]struct{}{"x": {}, "y": {}}
	samples := []T900x155Sample{
		T900x155makeSample("a", 500, 800, 900),
		T900x155makeSample("a", 300, 700, 800), // duplicate
		T900x155makeSample("x", 1500, 1600, 0),
	}
	v := T900x155Audit(samples, fit, 1000, 2000, 100, trainIDs, testIDs)
	if len(v) != 1 || v[0].Code != 3 {
		t.Fatalf("expected duplicate violation, got %v", v)
	}
}

func TestT900x155AuditIDDisjointViolation(t *testing.T) {
	fit := int64(1000)
	trainIDs := map[string]struct{}{"a": {}, "b": {}}
	testIDs := map[string]struct{}{"a": {}, "x": {}}
	samples := []T900x155Sample{
		T900x155makeSample("x", 1500, 1600, 0),
	}
	v := T900x155Audit(samples, fit, 1000, 2000, 100, trainIDs, testIDs)
	if len(v) != 1 || v[0].Code != 4 {
		t.Fatalf("expected disjoint violation, got %v", v)
	}
}

func TestT900x155AuditMissingMetadata(t *testing.T) {
	fit := int64(1000)
	trainIDs := map[string]struct{}{"a": {}, "b": {}}
	testIDs := map[string]struct{}{"x": {}, "y": {}}
	samples := []T900x155Sample{
		T900x155makeSample("a", 500, 800, 900),
		T900x155makeSample("unknown", 500, 800, 900),
	}
	v := T900x155Audit(samples, fit, 1000, 2000, 100, trainIDs, testIDs)
	if len(v) != 1 || v[0].Code != 1 {
		t.Fatalf("expected missing metadata violation, got %v", v)
	}
}

func TestT900x155AuditEmbargoViolation(t *testing.T) {
	fit := int64(1000)
	trainIDs := map[string]struct{}{"a": {}}
	testIDs := map[string]struct{}{"x": {}}
	samples := []T900x155Sample{T900x155makeSample("x", 1500, 1600, 0)}
	// embargo equal to difference between decision and cutoff
	v := T900x155Audit(samples, fit, 1000, 2000, 600, trainIDs, testIDs)
	if len(v) != 1 || v[0].Code != 5 {
		t.Fatalf("expected embargo violation, got %v", v)
	}
}

func TestT900x155AuditOverflowViolation(t *testing.T) {
	fit := int64(math.MaxInt64 - 10)
	trainIDs := map[string]struct{}{"a": {}}
	testIDs := map[string]struct{}{"x": {}}
	samples := []T900x155Sample{T900x155makeSample("x", 1500, 1600, 0)}
	v := T900x155Audit(samples, fit, 1000, 2000, 20, trainIDs, testIDs)
	if len(v) != 1 || v[0].Code != 6 {
		t.Fatalf("expected overflow violation, got %v", v)
	}
}

func TestT900x155AuditTimeOrderingViolation(t *testing.T) {
	fit := int64(1000)
	trainIDs := map[string]struct{}{"a": {}}
	testIDs := map[string]struct{}{"x": {}}
	samples := []T900x155Sample{T900x155makeSample("x", 2000, 1500, 1500)}
	v := T900x155Audit(samples, fit, 1000, 2000, 100, trainIDs, testIDs)
	if len(v) != 1 || v[0].Code != 2 {
		t.Fatalf("expected time ordering violation, got %v", v)
	}
}

func TestT900x155AuditShuffleInvariance(t *testing.T) {
	fit := int64(1000)
	trainIDs := map[string]struct{}{"a": {}, "b": {}}
	testIDs := map[string]struct{}{"x": {}, "y": {}}
	samples := []T900x155Sample{
		T900x155makeSample("a", 500, 800, 900),
		T900x155makeSample("b", 0, 1, 100),
		T900x155makeSample("x", 1500, 1600, 0),
		T900x155makeSample("y", 1700, 1800, 0),
	}
	v1 := T900x155Audit(samples, fit, 1000, 2000, 100, trainIDs, testIDs)
	// Shuffle
	samplesShuffled := []T900x155Sample{samples[3], samples[0], samples[2], samples[1]}
	v2 := T900x155Audit(samplesShuffled, fit, 1000, 2000, 100, trainIDs, testIDs)
	if len(v1) != len(v2) {
		t.Fatalf("violation count differs after shuffle: %v vs %v", v1, v2)
	}
	for i, v := range v1 {
		if v != v2[i] {
			t.Fatalf("violation mismatch after shuffle at %d: %v vs %v", i, v1, v2)
		}
	}
}
