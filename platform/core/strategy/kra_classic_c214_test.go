package strategy

import "testing"

func TestPortfolioTotalPremium(t *testing.T) {
	opts := []Option{
		{Instrument: "OPT1", Premium: 100.0},
		{Instrument: "OPT2", Premium: 200.0},
		{Instrument: "OPT3", Premium: -50.0},
	}
	p := NewPortfolio(opts)
	got := p.TotalPremium()
	want := 250.0
	if got != want {
		t.Errorf("total premium = %v, want %v", got, want)
	}
}
