package strategy

import (
	"math"
	"testing"
)

func kilfs07CloseEnough(a, b, eps float64) bool {
	return math.Abs(a-b) < eps
}

func TestKILFS07SingleFamily(t *testing.T) {
	f := KILFS07Factor{Tags: []string{"A"}, Weight: 100}
	res := KILFS07ComputeConcentration([]KILFS07Factor{f}, false)
	if !kilfs07CloseEnough(res.HHI, 1.0, 1e-12) {
		t.Fatalf("expected HHI 1.0 got %v", res.HHI)
	}
	if !kilfs07CloseEnough(res.EffectiveFamily, 1.0, 1e-12) {
		t.Fatalf("expected EffectiveFamily 1.0 got %v", res.EffectiveFamily)
	}
}

func TestKILFS07EqualGroups(t *testing.T) {
	a := KILFS07Factor{Tags: []string{"A"}, Weight: 50}
	b := KILFS07Factor{Tags: []string{"B"}, Weight: 50}
	res := KILFS07ComputeConcentration([]KILFS07Factor{a, b}, false)
	if !kilfs07CloseEnough(res.HHI, 0.5, 1e-12) {
		t.Fatalf("expected HHI 0.5 got %v", res.HHI)
	}
	if !kilfs07CloseEnough(res.EffectiveFamily, 2.0, 1e-12) {
		t.Fatalf("expected EffectiveFamily 2.0 got %v", res.EffectiveFamily)
	}
}

func TestKILFS07NegativeWeights(t *testing.T) {
	a := KILFS07Factor{Tags: []string{"A"}, Weight: -100}
	b := KILFS07Factor{Tags: []string{"B"}, Weight: 100}
	res := KILFS07ComputeConcentration([]KILFS07Factor{a, b}, false)
	if !kilfs07CloseEnough(res.HHI, 0.5, 1e-12) {
		t.Fatalf("negative weight test HHI %v", res.HHI)
	}
}

func TestKILFS07MultiLabelSplit(t *testing.T) {
	f := KILFS07Factor{Tags: []string{"A", "B"}, Weight: 100}
	res := KILFS07ComputeConcentration([]KILFS07Factor{f}, false)
	if !kilfs07CloseEnough(res.HHI, 0.5, 1e-12) {
		t.Fatalf("multi-label split HHI %v", res.HHI)
	}
}

func TestKILFS07UnknownMass(t *testing.T) {
	f := KILFS07Factor{Tags: []string{"UNKNOWN"}, Weight: 100}
	res := KILFS07ComputeConcentration([]KILFS07Factor{f}, false)
	if res.TotalMass != 0 {
		t.Fatalf("expected TotalMass 0 got %v", res.TotalMass)
	}
	if res.UnknownMass != 100 {
		t.Fatalf("expected UnknownMass 100 got %v", res.UnknownMass)
	}
	if res.HHI != 0 {
		t.Fatalf("expected HHI 0 got %v", res.HHI)
	}
}

func TestKILFS07ZeroWeight(t *testing.T) {
	f := KILFS07Factor{Tags: []string{"A"}, Weight: 0}
	res := KILFS07ComputeConcentration([]KILFS07Factor{f}, false)
	if res.TotalMass != 0 {
		t.Fatalf("expected TotalMass 0 got %v", res.TotalMass)
	}
}

func TestKILFS07Entropy(t *testing.T) {
	a := KILFS07Factor{Tags: []string{"A"}, Weight: 50}
	b := KILFS07Factor{Tags: []string{"B"}, Weight: 50}
	res := KILFS07ComputeConcentration([]KILFS07Factor{a, b}, true)
	// entropy for two equal probs: -2*(0.5*ln0.5)= -ln0.25 = 1.3862943611
	if !kilfs07CloseEnough(res.Entropy, 1.3862943611198906, 1e-12) {
		t.Fatalf("expected entropy 1.3862943611 got %v", res.Entropy)
	}
}

func TestKILFS07Immutability(t *testing.T) {
	f := KILFS07Factor{Tags: []string{"A"}, Weight: 100}
	slice := []KILFS07Factor{f}
	_ = KILFS07ComputeConcentration(slice, false)
	if len(slice) != 1 {
		t.Fatalf("slice length changed")
	}
	if slice[0].Weight != 100 {
		t.Fatalf("factor mutated")
	}
}

// End of tests
