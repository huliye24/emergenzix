package historical

import (
	"math"
	"testing"
)

func TestT900x164ComputeResearchFrictionStress_ValidInput(t *testing.T) {
	opps := []T900x164Opportunity{
		{ID: "1", GrossC: 10, GrossB: 8, CostC: 2, CostB: 1},
		{ID: "2", GrossC: -5, GrossB: -3, CostC: 0, CostB: 4},
	}
	mults := []float64{1.0, 0.5}

	res, err := T900x164ComputeResearchFrictionStress(opps, mults)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(res) != 2 {
		t.Fatalf("expected 2 results, got %d", len(res))
	}

	// Verify multiplier 1.0
	r0 := res[0]
	if r0.Multiplier != 1.0 {
		t.Fatalf("expected multiplier 1.0, got %v", r0.Multiplier)
	}
	if r0.TotalCount != 2 {
		t.Fatalf("expected count 2, got %d", r0.TotalCount)
	}
	if r0.NegCount != 0 || r0.ZeroCount != 0 || r0.PosCount != 2 {
		t.Fatalf("expected 2 positives, got neg %d zero %d pos %d", r0.NegCount, r0.ZeroCount, r0.PosCount)
	}
	if want := 1.5; math.Abs(r0.MeanDiff-want) > 1e-9 {
		t.Fatalf("expected mean %v, got %v", want, r0.MeanDiff)
	}

	// Verify multiplier 0.5
	r1 := res[1]
	if r1.Multiplier != 0.5 {
		t.Fatalf("expected multiplier 0.5, got %v", r1.Multiplier)
	}
	if r1.ZeroCount != 1 || r1.PosCount != 1 {
		t.Fatalf("expected 1 zero and 1 positive, got zero %d pos %d", r1.ZeroCount, r1.PosCount)
	}
	if want := 0.75; math.Abs(r1.MeanDiff-want) > 1e-9 {
		t.Fatalf("expected mean %v, got %v", want, r1.MeanDiff)
	}
}

func TestT900x164ComputeResearchFrictionStress_DuplicateIDs(t *testing.T) {
	opps := []T900x164Opportunity{{ID: "dup", GrossC: 1, GrossB: 2, CostC: 0, CostB: 0}, {ID: "dup", GrossC: 3, GrossB: 4, CostC: 0, CostB: 0}}
	_, err := T900x164ComputeResearchFrictionStress(opps, []float64{1})
	if err == nil {
		t.Fatalf("expected error for duplicate IDs, got nil")
	}
}

func TestT900x164ComputeResearchFrictionStress_NegativeCost(t *testing.T) {
	opps := []T900x164Opportunity{{ID: "1", GrossC: 1, GrossB: 2, CostC: -1, CostB: 0}}
	_, err := T900x164ComputeResearchFrictionStress(opps, []float64{1})
	if err == nil {
		t.Fatalf("expected error for negative cost, got nil")
	}
}

func TestT900x164ComputeResearchFrictionStress_NaN(t *testing.T) {
	opps := []T900x164Opportunity{{ID: "1", GrossC: math.NaN(), GrossB: 2, CostC: 0.1, CostB: 0}}
	_, err := T900x164ComputeResearchFrictionStress(opps, []float64{1})
	if err == nil {
		t.Fatalf("expected error for NaN gross, got nil")
	}
}

func TestT900x164ComputeResearchFrictionStress_Overflow(t *testing.T) {
	// multiplier very large to cause overflow when multiplied by cost
	opps := []T900x164Opportunity{{ID: "1", GrossC: 1, GrossB: 1, CostC: 1e308, CostB: 1e308}}
	_, err := T900x164ComputeResearchFrictionStress(opps, []float64{1e308})
	if err == nil {
		t.Fatalf("expected error for overflow result, got nil")
	}
}

func TestT900x164ComputeResearchFrictionStress_NoMutation(t *testing.T) {
	opps := []T900x164Opportunity{{ID: "1", GrossC: 5, GrossB: 3, CostC: 1, CostB: 1}}
	original := make([]T900x164Opportunity, len(opps))
	copy(original, opps)
	_, err := T900x164ComputeResearchFrictionStress(opps, []float64{1})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for i := range opps {
		if opps[i] != original[i] {
			t.Fatalf("input mutated: index %d changed from %+v to %+v", i, original[i], opps[i])
		}
	}
}
