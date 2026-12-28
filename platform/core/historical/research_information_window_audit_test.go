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
		T900x155makeSample("b", 1, 1, 100),
		T900x155makeSample("c", 100, 200, 500),
		T900x155makeSample("x", 1500, 1600, 2500),
		T900x155makeSample("y", 1700, 1800, 2600),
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
		T900x155makeSample("x", 1500, 1600, 2500),
	}
	v := T900x155Audit(samples, fit, 1000, 2000, 100, trainIDs, testIDs)
	if !T900x155HasCode(v, 3) {
		t.Fatalf("expected duplicate violation, got %v", v)
	}
}

func TestT900x155AuditIDDisjointViolation(t *testing.T) {
	fit := int64(1000)
	trainIDs := map[string]struct{}{"a": {}, "b": {}}
	testIDs := map[string]struct{}{"a": {}, "x": {}}
	samples := []T900x155Sample{
		T900x155makeSample("x", 1500, 1600, 2500),
	}
	v := T900x155Audit(samples, fit, 1000, 2000, 100, trainIDs, testIDs)
	if !T900x155HasCode(v, 4) {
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
	if !T900x155HasCode(v, 1) {
		t.Fatalf("expected missing metadata violation, got %v", v)
	}
}

func TestT900x155AuditEmbargoViolation(t *testing.T) {
	fit := int64(1000)
	trainIDs := map[string]struct{}{"a": {}}
	testIDs := map[string]struct{}{"x": {}}
	samples := []T900x155Sample{T900x155makeSample("x", 1500, 1600, 2500)}
	// embargo equal to difference between decision and cutoff
	v := T900x155Audit(samples, fit, 1000, 2000, 600, trainIDs, testIDs)
	if !T900x155HasCode(v, 5) {
		t.Fatalf("expected embargo violation, got %v", v)
	}
}

func TestT900x155AuditOverflowViolation(t *testing.T) {
	fit := int64(math.MaxInt64 - 10)
	trainIDs := map[string]struct{}{"a": {}}
	testIDs := map[string]struct{}{"x": {}}
	samples := []T900x155Sample{T900x155makeSample("x", 1500, 1600, 2500)}
	v := T900x155Audit(samples, fit, 1000, 2000, 20, trainIDs, testIDs)
	if !T900x155HasCode(v, 6) {
		t.Fatalf("expected overflow violation, got %v", v)
	}
}

func TestT900x155AuditTimeOrderingViolation(t *testing.T) {
	fit := int64(1000)
	trainIDs := map[string]struct{}{"a": {}}
	testIDs := map[string]struct{}{"x": {}}
	samples := []T900x155Sample{T900x155makeSample("x", 2000, 1500, 1500)}
	v := T900x155Audit(samples, fit, 1000, 2000, 100, trainIDs, testIDs)
	if !T900x155HasCode(v, 2) {
		t.Fatalf("expected time ordering violation, got %v", v)
	}
}

func TestT900x155AuditShuffleInvariance(t *testing.T) {
	fit := int64(1000)
	trainIDs := map[string]struct{}{"a": {}, "b": {}}
	testIDs := map[string]struct{}{"x": {}, "y": {}}
	samples := []T900x155Sample{
		T900x155makeSample("a", 500, 800, 900),
		T900x155makeSample("b", 1, 1, 100),
		T900x155makeSample("x", 1500, 1600, 2500),
		T900x155makeSample("y", 1700, 1800, 2600),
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

func TestT900x155MissingRegisteredAndLabel(t *testing.T) {
	train := map[string]struct{}{"a": {}, "missing": {}}
	test := map[string]struct{}{"x": {}}
	s := []T900x155Sample{{"a", 1, 2, 0}, {"x", 1500, 1600, 0}}
	if v := T900x155Audit(s, 1000, 1200, 2000, 100, train, test); len(v) == 0 {
		t.Fatal("missing registered member and label incorrectly accepted")
	}
	if v := T900x155Audit(nil, 1000, 1200, 2000, 100, nil, nil); len(v) == 0 {
		t.Fatal("empty folds accepted")
	}
}

func T900x155HasCode(v []T900x155Violation, code int) bool {
	for _, x := range v {
		if x.Code == code {
			return true
		}
	}
	return false
}
func TestT900x155DenominatorsAndTimeContract(t *testing.T) {
	train := map[string]struct{}{"a": {}}
	test := map[string]struct{}{"x": {}}
	s := []T900x155Sample{{"a", 1, 2, 3}, {"x", 10, 11, 20}}
	r := T900x155AuditReport(s, 3, 10, 12, 7, train, test)
	if len(r.Violations) != 0 || r.ExpectedTrain != 1 || r.ExpectedTest != 1 || r.UniqueRows != 2 || r.ObservedTrain != 1 || r.ObservedTest != 1 {
		t.Fatal(r)
	}
	if v := T900x155Audit(s, 3, 10, 12, 8, train, test); !T900x155HasCode(v, 5) {
		t.Fatal(v)
	}
	if v := T900x155Audit(s, 3, 12, 10, 1, train, test); !T900x155HasCode(v, 9) {
		t.Fatal(v)
	}
	s[0].Label = 12
	if v := T900x155Audit(s, 3, 10, 12, 1, train, test); !T900x155HasCode(v, 8) {
		t.Fatal(v)
	}
	s[0].Label = 3
	s[1].Availability = 12
	if v := T900x155Audit(s, 3, 10, 12, 1, train, test); !T900x155HasCode(v, 2) {
		t.Fatal(v)
	}
	s[1].Availability = -1
	if v := T900x155Audit(s, 3, 10, 12, 1, train, test); !T900x155HasCode(v, 1) {
		t.Fatal(v)
	}
	r = T900x155AuditReport(s[:1], 3, 10, 12, 1, train, test)
	if r.ObservedTest != 0 || r.ExpectedTest != 1 || !T900x155HasCode(r.Violations, 1) {
		t.Fatal(r)
	}
	if v := T900x155Audit(make([]T900x155Sample, T900x155MaxSamples+1), 3, 10, 12, 1, train, test); !T900x155HasCode(v, 10) {
		t.Fatal(v)
	}
}
