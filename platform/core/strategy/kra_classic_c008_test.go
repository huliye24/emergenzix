package strategy

import (
	"testing"
)

func T900x321approxEqual(a, b, eps float64) bool {
	if a < b {
		return b-a <= eps
	}
	return a-b <= eps
}

func TestT900x321Allocate_Normal(t *testing.T) {
	s := T900x321VolatilityC008Strategy{}
	vols := map[string]float64{"BTC": 0.2, "ETH": 0.4, "XRP": 0.1}
	total := 1200.0
	alloc := s.Allocate(vols, total)

	expected := map[string]float64{
		"BTC": 1200 * 5 / 17.5,
		"ETH": 1200 * 2.5 / 17.5,
		"XRP": 1200 * 10 / 17.5,
	}
	if len(alloc) != len(expected) {
		t.Fatalf("allocation length mismatch: got %d expected %d", len(alloc), len(expected))
	}
	var sum float64
	for sym, val := range alloc {
		exp, ok := expected[sym]
		if !ok {
			t.Fatalf("unexpected instrument %s in allocation", sym)
		}
		if !T900x321approxEqual(val, exp, 1e-6) {
			t.Fatalf("allocation for %s differs: got %g, expected %g", sym, val, exp)
		}
		sum += val
	}
	if !T900x321approxEqual(sum, total, 1e-6) {
		t.Fatalf("total allocation %g does not equal total risk %g", sum, total)
	}
}

func TestT900x321Allocate_ZeroVol(t *testing.T) {
	s := T900x321VolatilityC008Strategy{}
	vols := map[string]float64{"BTC": 0.0, "ETH": 0.0}
	alloc := s.Allocate(vols, 1000)
	if len(alloc) != 0 {
		t.Fatalf("expected empty allocation for zero vol, got %d entries", len(alloc))
	}
}

func TestT900x321Allocate_Empty(t *testing.T) {
	s := T900x321VolatilityC008Strategy{}
	alloc := s.Allocate(nil, 500)
	if len(alloc) != 0 {
		t.Fatalf("expected empty allocation for nil vol map, got %d entries", len(alloc))
	}
}

func TestT900x321Allocate_NegativeValues(t *testing.T) {
	s := T900x321VolatilityC008Strategy{}
	vols := map[string]float64{"BTC": -0.2, "ETH": 0.3}
	alloc := s.Allocate(vols, 1000)
	if len(alloc) != 1 {
		t.Fatalf("expected allocation for one positive vol, got %d entries", len(alloc))
	}
	if _, ok := alloc["BTC"]; ok {
		t.Fatalf("BTC with negative vol should not receive allocation")
	}
	if _, ok := alloc["ETH"]; !ok {
		t.Fatalf("ETH should receive allocation")
	}
}
