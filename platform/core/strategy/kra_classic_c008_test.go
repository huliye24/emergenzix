package strategy

import (
	"math"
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
	if got := s.Allocate(map[string]float64{"BTC": -0.2, "ETH": 0.3}, 1000); len(got) != 0 {
		t.Fatalf("invalid roster must fail closed, got %v", got)
	}
}

func TestT900x321TinyAndInvalidVolatility(t *testing.T) {
	s := T900x321VolatilityC008Strategy{}
	got := s.Allocate(map[string]float64{"a": math.SmallestNonzeroFloat64, "b": math.SmallestNonzeroFloat64}, 1)
	if len(got) != 2 || got["a"] != 0.5 || got["b"] != 0.5 {
		t.Fatalf("tiny volatility result %v", got)
	}
}
func TestT900x321InvalidRosterMustFailClosed(t *testing.T) {
	s := T900x321VolatilityC008Strategy{}
	for _, bad := range []float64{0, -1, math.NaN(), math.Inf(1)} {
		if x := s.Allocate(map[string]float64{"a": 0.1, "b": bad}, 1); len(x) != 0 {
			t.Fatalf("partial/nonfinite allocation %v", x)
		}
	}
	if x := s.Allocate(map[string]float64{"a": 0.1}, math.NaN()); len(x) != 0 {
		t.Fatalf("nonfinite budget %v", x)
	}
}

func c008Fixture() (C008Plan, []C008Input) {
	p := C008Plan{Scope: "SYNTHETIC_ENGINEERING", Dataset: "x", Version: "v1", Source: "synthetic", Venue: "v", Split: "sealed", EstimateUnit: "ANNUALIZED_VOL_BASIS_POINTS", ReturnUnit: "RETURN_BASIS_POINTS", TimeUnit: "UTC_UNIX_MS", FrozenAt: 1, Cutoff: 100, GrossPPM: 1000000, MaxWeightPPM: 1000000, TargetVolBP: 500, FeeBP: 2, SlippageBP: 1, FundingBP: 1, Assets: []string{"SYNTH-A", "SYNTH-B"}, Cases: []C008Case{{"a", 20, 30}, {"b", 60, 70}}}
	var x []C008Input
	for _, c := range p.Cases {
		for i, a := range p.Assets {
			x = append(x, C008Input{CaseID: c.ID, Dataset: p.Dataset, Version: p.Version, Venue: p.Venue, Split: p.Split, Instrument: a, EstimateEnd: c.DecisionAt - 10, EstimateAvailableAt: c.DecisionAt - 5, VolBP: []int64{1000, 2000}[i], ReturnEnd: c.OutcomeAt, ReturnAvailableAt: c.OutcomeAt + 1, ReturnBP: []int64{100, -100}[i], EstimateKnown: true, ReturnKnown: true})
		}
	}
	return p, x
}
func TestC008PairedAllocationConservativeBound(t *testing.T) {
	p, x := c008Fixture()
	r, e := C008Compare(p, x)
	if e != nil || !r.CompleteEconomics || r.Compared != 2 || r.Rows[0].BaselineRiskScaled != 1500000000 || r.Rows[0].ManagedRiskScaled > 500000000 || r.Rows[0].ManagedPPM[0] != 250000 || r.Rows[0].ManagedPPM[1] != 125000 || r.Rows[0].BaselineNetScaled != -4000000 || r.Rows[0].ManagedNetScaled != 11000000 || r.TotalNetScaled[0] != -8000000 {
		t.Fatalf("%+v %v", r, e)
	}
	// Outcome has no influence on predeclared allocation.
	x[0].ReturnBP = -500
	r2, e := C008Compare(p, x)
	if e != nil || r2.Rows[0].ManagedPPM[0] != r.Rows[0].ManagedPPM[0] || r2.Rows[0].ManagedPPM[1] != r.Rows[0].ManagedPPM[1] {
		t.Fatal("future outcome changed weights")
	}
}
func TestC008MissingAndZeroAreUnknownRoster(t *testing.T) {
	p, x := c008Fixture()
	x[0].VolBP = 0
	x[3].EstimateAvailableAt = 61
	r, e := C008Compare(p, x)
	if e != nil || r.Unknown != 2 || r.Compared != 0 || r.InvalidOrMissingEstimate != 2 || r.CompleteEconomics || len(r.Rows[0].BaselinePPM) != 0 {
		t.Fatalf("%+v %v", r, e)
	}
	p, x = c008Fixture()
	x[0].VolBP = -1
	if _, e = C008Compare(p, x); e == nil {
		t.Fatal("negative vol accepted")
	}
	p, x = c008Fixture()
	x[0].ReturnAvailableAt = 101
	r, e = C008Compare(p, x)
	if e != nil || r.Unknown != 1 || r.MissingOutcome != 1 || r.AllocationKnown != 2 || len(r.Rows[0].ManagedPPM) != 2 || r.Rows[0].Status != "SYNTHETIC_ALLOCATION_OUTCOME_UNKNOWN" || r.CompleteEconomics {
		t.Fatalf("%+v %v", r, e)
	}
}
