package historical

import (
	"math"
	"testing"
)

func TestCalculateMissingness(t *testing.T) {
	data := map[string][]float64{
		"A": []float64{1, 2, math.NaN(), 4},
		"B": []float64{5, math.NaN(), math.NaN(), 8},
		"C": []float64{9, 10, 11, math.NaN()},
	}
	mm, err := CalculateMissingness(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Variable missing counts
	if mm.MissingCount["A"] != 1 {
		t.Errorf("A missing count expected 1, got %d", mm.MissingCount["A"])
	}
	if mm.MissingCount["B"] != 2 {
		t.Errorf("B missing count expected 2, got %d", mm.MissingCount["B"])
	}
	if mm.MissingCount["C"] != 1 {
		t.Errorf("C missing count expected 1, got %d", mm.MissingCount["C"])
	}
	// Pair missing counts
	if mm.PairMissing[[2]string{"A", "B"}] != 1 {
		t.Errorf("A-B joint missing expected 1, got %d", mm.PairMissing[[2]string{"A", "B"}])
	}
	if mm.PairMissing[[2]string{"A", "C"}] != 0 {
		t.Errorf("A-C joint missing expected 0, got %d", mm.PairMissing[[2]string{"A", "C"}])
	}
	if mm.PairMissing[[2]string{"B", "C"}] != 0 {
		t.Errorf("B-C joint missing expected 0, got %d", mm.PairMissing[[2]string{"B", "C"}])
	}
	// Pair effective denom
	if mm.PairEffectiveDenom[[2]string{"A", "B"}] != 2 {
		t.Errorf("A-B denom expected 2, got %d", mm.PairEffectiveDenom[[2]string{"A", "B"}])
	}
	if mm.PairEffectiveDenom[[2]string{"A", "C"}] != 2 {
		t.Errorf("A-C denom expected 2, got %d", mm.PairEffectiveDenom[[2]string{"A", "C"}])
	}
	if mm.PairEffectiveDenom[[2]string{"B", "C"}] != 1 {
		t.Errorf("B-C denom expected 1, got %d", mm.PairEffectiveDenom[[2]string{"B", "C"}])
	}
}

func TestResearchMissingnessNoNameSpecialCases(t *testing.T) {
	mm, e := CalculateMissingness(map[string][]float64{"B": {1, 2}, "C": {3, math.NaN()}})
	if e != nil || mm.MissingCount["C"] != 1 || mm.PairMissing[[2]string{"B", "C"}] != 0 {
		t.Fatal(mm, e)
	}
}

func TestResearchMissingnessFrozenWindows(t *testing.T) {
	p := ResearchMissingPlan{"SYNTHETIC_OFFLINE", "D", "V", "UTC-ms", 0, 10, 10, 4, map[string]string{"A": "ticks", "B": "lots"}, []ResearchMissingWindow{{"first", 0, 2}, {"second", 2, 4}}}
	d := map[string][]float64{"A": {0, math.NaN(), 1, 2}, "B": {0, math.NaN(), math.NaN(), 3}}
	r, e := AuditResearchMissingness(p, d)
	if e != nil || r.ActualVerified || len(r.Windows) != 2 {
		t.Fatal(r, e)
	}
	a, b := r.Windows[0], r.Windows[1]
	k := [2]string{"A", "B"}
	if a.StartAt != 10 || a.EndExclusiveAt != 30 || a.Matrix.PairMissing[k] != 1 || a.Matrix.PairEffectiveDenom[k] != 1 || b.Matrix.PairMissing[k] != 0 || b.Matrix.PairExpectedDenom[k] != 2 || b.Matrix.ObservedCount["A"] != 2 {
		t.Fatal(r)
	}
	r.Plan.Units["A"] = "changed"
	if p.Units["A"] != "ticks" {
		t.Fatal("alias")
	}
	d["A"][0] = math.Inf(1)
	if _, e = AuditResearchMissingness(p, d); e == nil {
		t.Fatal("infinity accepted")
	}
}
func TestResearchMissingnessEmptyAndBounds(t *testing.T) {
	r, e := CalculateMissingness(map[string][]float64{"A": {}})
	if e != nil || r.Status != "UNKNOWN_EMPTY_WINDOW" || r.PairExpectedDenom[[2]string{"A", "A"}] != 0 {
		t.Fatal(r, e)
	}
	if _, e = CalculateMissingness(map[string][]float64{"A": {1}, "B": {}}); e == nil {
		t.Fatal("ragged accepted")
	}
}
