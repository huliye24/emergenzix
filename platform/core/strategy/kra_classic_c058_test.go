package strategy

import (
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func TestKRAC058KRAClassicC058_IDVersion(t *testing.T) {
	s := &KRAC058KRAClassicC058{}
	if got, want := s.ID(), "C058"; got != want {
		t.Fatalf("ID() = %s, want %s", got, want)
	}
	if got, want := s.Version(), 1; got != want {
		t.Fatalf("Version() = %d, want %d", got, want)
	}
}

func TestKRAC058KRAClassicC058_OnBar_HighVol(t *testing.T) {
	s := &KRAC058KRAClassicC058{}
	bar := domain.Bar{
		Instrument: "BTCUSDT",
		High:       110,
		Low:        90,
		Close:      100,
	}
	decisions := s.OnBar(Context{}, bar)
	if got, want := len(decisions), 2; got != want {
		t.Fatalf("expected 2 decisions, got %d", got)
	}
	d := decisions[0]
	if d.Kind != domain.DecisionEnter || d.Side != domain.Long {
		t.Errorf("expected enter long, got %v", d)
	}
	if d.RiskUSDT != 1000 {
		t.Errorf("expected RiskUSDT=1000, got %v", d.RiskUSDT)
	}
}

func TestKRAC058KRAClassicC058_OnBar_LowVol(t *testing.T) {
	s := &KRAC058KRAClassicC058{}
	bar := domain.Bar{
		Instrument: "BTCUSDT",
		High:       101,
		Low:        99,
		Close:      100,
	}
	decisions := s.OnBar(Context{}, bar)
	if len(decisions) != 0 {
		t.Fatalf("expected 0 decisions for low volatility, got %d", len(decisions))
	}
}
