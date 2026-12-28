package strategy

import "testing"

func TestKRAC096KRAClassicC096Strategy_Evaluate(t *testing.T) {
	strat := KRAC096NewKRAClassicC096Strategy()

	// Typical progression: start 100, peak 150, end 130
	equity := []float64{100, 120, 150, 140, 130}
	res := strat.Evaluate(equity)

	if res.Initial != 100 {
		t.Errorf("expected Initial 100, got %v", res.Initial)
	}
	if res.MaxProfit != 150 {
		t.Errorf("expected MaxProfit 150, got %v", res.MaxProfit)
	}
	if res.Final != 130 {
		t.Errorf("expected Final 130, got %v", res.Final)
	}
	if res.Drawdown != 20 {
		t.Errorf("expected Drawdown 20, got %v", res.Drawdown)
	}
	if res.DrawdownRel != 0.13333333333333333 {
		t.Errorf("unexpected DrawdownRel %v", res.DrawdownRel)
	}
	if res.ExtremeFailure {
		t.Errorf("did not expect ExtremeFailure true")
	}
}

func TestKRAC096KRAClassicC096Strategy_Empty(t *testing.T) {
	strat := KRAC096NewKRAClassicC096Strategy()
	res := strat.Evaluate(nil)
	if res.Initial != 0 || res.MaxProfit != 0 || res.Final != 0 {
		t.Errorf("expected zeroed result for empty input: %+v", res)
	}
}

func TestKRAC096KRAClassicC096Strategy_ExtremeFailure(t *testing.T) {
	strat := KRAC096NewKRAClassicC096Strategy()
	equity := []float64{100, 80, 60, -10}
	res := strat.Evaluate(equity)
	if !res.ExtremeFailure {
		t.Errorf("expected ExtremeFailure true for negative final equity")
	}
}
