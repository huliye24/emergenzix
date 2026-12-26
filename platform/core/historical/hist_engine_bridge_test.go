package historical

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
	"testing"
)

func histEngineFixture() ([]domain.Bar, []domain.Bar) {
	mk := func(n int, step int64, label string) []domain.Bar {
		bars := make([]domain.Bar, n)
		for i := range bars {
			ts := 400*86400000 - int64(n-i)*step
			bars[i] = domain.Bar{Instrument: "BTCUSDT", Interval: label, OpenTime: ts, CloseTime: ts + step - 1, Open: 10, Close: 10, High: 11, Low: 9}
		}
		return bars
	}
	return mk(262, 14400000, "4h"), mk(310, 86400000, "1d")
}
func TestHistEngineBridge(t *testing.T) {
	h, d := histEngineFixture()
	r, e := HistEngineBridge("BTCUSDT", "state64/v1", h, d, 2)
	if e != nil || !r.Reconciled || r.Run.Trades != 0 {
		t.Fatal(e, r)
	}
	if _, e = HistEngineBridge("BTCUSDT", "unknown", h, d, 2); e == nil {
		t.Fatal("fallback")
	}
	a, e := HistDecisionPanel(h, d)
	if e != nil || len(a) != 50 {
		t.Fatal(e, len(a))
	}
	h[260].Close = 11
	d[309].Close = 11
	b, e := HistDecisionPanel(h, d)
	if e != nil || a[0] != b[0] || a[1] != b[1] {
		t.Fatal("lookahead")
	}
	h[0].OpenTime++
	if _, e = HistEngineBridge("BTCUSDT", "state64/v1", h, d, 2); e == nil {
		t.Fatal("gap")
	}
}
