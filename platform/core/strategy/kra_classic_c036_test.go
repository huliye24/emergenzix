package strategy

import (
    "testing"
    "github.com/huliye24/emergenzix/platform/core/domain"
)

func TestKRAClassicC036_OnBar_NoDecision(t *testing.T) {
    strat := &KRAClassicC036{}
    if strat.ID() != "C036" {
        t.Fatalf("expected ID C036, got %s", strat.ID())
    }
    if strat.Version() != 1 {
        t.Fatalf("expected version 1, got %d", strat.Version())
    }
    ctx := Context{Instrument: "BTCUSDT", NowMs: 0, EquityUSDT: 1000}
    bar := domain.Bar{Instrument: "BTCUSDT", Open: 100, Close: 101, High: 102, Low: 99, OpenTime: 1000, CloseTime: 2000}
    decisions := strat.OnBar(ctx, bar)
    if len(decisions) != 0 {
        t.Fatalf("expected no decisions, got %d", len(decisions))
    }
}
