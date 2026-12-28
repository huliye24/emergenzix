package strategy

import "testing"

func TestT900x320CrossSectionRelativeStrengthMomentum(t *testing.T) {
	symbols := []T900x320SymbolData{
		{Symbol: "A", Prices: []float64{100, 110, 120}},
		{Symbol: "B", Prices: []float64{200, 190, 180}},
		{Symbol: "C", Prices: []float64{300, 305, 310}},
	}
	res := T900x320CrossSectionRelativeStrengthMomentum(symbols, 1)
	expected := []string{"A", "C", "B"}
	if len(res) != len(expected) {
		t.Fatalf("expected %d symbols, got %d", len(expected), len(res))
	}
	for i, s := range expected {
		if res[i] != s {
			t.Fatalf("index %d: expected %s, got %s", i, s, res[i])
		}
	}
}

func TestT900x320CrossSectionRelativeStrengthMomentumSkip(t *testing.T) {
	symbols := []T900x320SymbolData{{Symbol: "X", Prices: []float64{1, 2, 3}}}
	res := T900x320CrossSectionRelativeStrengthMomentum(symbols, 5)
	if len(res) != 0 {
		t.Fatalf("expected empty result, got %v", res)
	}
}
