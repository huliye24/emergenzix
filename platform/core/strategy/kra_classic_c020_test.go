package strategy

import (
	"math"
	"testing"
)

func TestT900x330EvaluateTrend(t *testing.T) {
	s, err := T900x330NewKRAClassicC020(1.0, 5)
	if err != nil {
		t.Fatalf("constructor error: %v", err)
	}
	// A strictly increasing series with average change per tick > 1
	prices := []float64{100, 101, 103, 106, 110, 115} // average slope ~3
	state, err := s.Evaluate(prices)
	if err != nil {
		t.Fatalf("evaluate error: %v", err)
	}
	if state != "trend" {
		t.Fatalf("expected trend, got %s", state)
	}
}

func TestT900x330EvaluateMeanReversion(t *testing.T) {
	s, err := T900x330NewKRAClassicC020(5.0, 5)
	if err != nil {
		t.Fatalf("constructor error: %v", err)
	}
	// Flat series  average slope < 5
	prices := []float64{100, 100, 100, 100, 100, 101}
	state, err := s.Evaluate(prices)
	if err != nil {
		t.Fatalf("evaluate error: %v", err)
	}
	if state != "mr" {
		t.Fatalf("expected mr, got %s", state)
	}
}

func TestT900x330InvalidParameters(t *testing.T) {
	if _, err := T900x330NewKRAClassicC020(-1, 5); err == nil {
		t.Fatalf("expected error for negative threshold")
	}
	if _, err := T900x330NewKRAClassicC020(1, 1); err == nil {
		t.Fatalf("expected error for window <= 1")
	}
}

// End of file

func TestT900x330DowntrendMustBeTrend(t *testing.T) {
	s, err := T900x330NewKRAClassicC020(1, 5)
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.Evaluate([]float64{115, 110, 106, 103, 101, 100})
	if err != nil || got != "trend" {
		t.Fatalf("negative trend: %q %v", got, err)
	}
}
func TestT900x330NonfiniteInputRejected(t *testing.T) {
	s, _ := T900x330NewKRAClassicC020(1, 5)
	if _, err := s.Evaluate([]float64{100, 100, 100, 100, math.NaN()}); err == nil {
		t.Fatal("NaN accepted")
	}
	if _, err := T900x330NewKRAClassicC020(math.Inf(1), 5); err == nil {
		t.Fatal("Inf threshold accepted")
	}
}

func c020Fixture() (C020Plan, []C020Observation) {
	p := C020Plan{Scope: "SYNTHETIC_ENGINEERING", Dataset: "x", Version: "v1", Source: "synthetic", Instrument: "SYNTH-X", Venue: "v", Split: "sealed", TimeUnit: "UTC_UNIX_MS", PriceUnit: "INTEGER_PRICE_TICKS", FrozenAt: 1, Cutoff: 200, Step: 10, TrendThresholdTicks: 10, Fee: 1, Slippage: 1, Funding: 1, Window: 3, HoldingSteps: 1, Cases: []C020Case{{"a", 50}, {"b", 130}}}
	var in []C020Observation
	for i, c := range p.Cases {
		prices := [][]int64{{120, 110, 100}, {100, 110, 105}}[i]
		x := C020Observation{CaseID: c.ID, Dataset: p.Dataset, Version: p.Version, Instrument: p.Instrument, Venue: p.Venue, Split: p.Split, Entry: C020Mark{c.DecisionAt + 10, c.DecisionAt + 10, 100, true}, Exit: C020Mark{c.DecisionAt + 20, c.DecisionAt + 20, 90, true}}
		for j, price := range prices {
			e := c.DecisionAt - int64(3-j)*10
			x.History = append(x.History, C020Mark{e, e, price, true})
		}
		in = append(in, x)
	}
	return p, in
}
func TestC020PairedCausalStateAndFixedBaselines(t *testing.T) {
	p, x := c020Fixture()
	r, e := C020Compare(p, x)
	if e != nil || !r.CompleteEconomics || r.TrendStates != 1 || r.MeanStates != 1 || r.Rows[0].Directions != [3]int64{-1, -1, 1} || r.Rows[1].Directions != [3]int64{0, 1, 0} || r.NetTicks != [3]int64{7, -6, -13} || r.DrawdownTicks[1] != 13 {
		t.Fatalf("%+v %v", r, e)
	}
	// Future outcome changes PnL but cannot select a state or past direction.
	x[0].Exit.Price = 150
	r2, e := C020Compare(p, x)
	if e != nil || r2.Rows[0].Directions != r.Rows[0].Directions || r2.Rows[0].State != r.Rows[0].State {
		t.Fatal("future outcome affected state")
	}
}
func TestC020UnknownNoBackfill(t *testing.T) {
	p, x := c020Fixture()
	x[0].History[2].AvailableAt = 51
	x[1].Exit.AvailableAt = 201
	r, e := C020Compare(p, x)
	if e != nil || r.Comparable != 0 || r.Unknown != 2 || r.StateKnown != 1 || r.CompleteEconomics {
		t.Fatalf("%+v %v", r, e)
	}
	p, x = c020Fixture()
	x[0].Entry.Price = 0
	if _, e = C020Compare(p, x); e == nil {
		t.Fatal("zero price accepted")
	}
}
