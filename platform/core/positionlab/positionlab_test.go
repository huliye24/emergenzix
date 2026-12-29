package positionlab

import (
	"math"
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func TestSizePositionRiskAndLeverageCap(t *testing.T) {
	in := SizingInput{
		Equity: 10000, EntryPrice: 100, StopPrice: 95,
		RiskFraction: 0.01, MaxLeverage: 2, FeeBps: 5, SlippageBps: 5,
	}
	got, err := SizePosition(in, SizeFixedRisk)
	if err != nil {
		t.Fatal(err)
	}
	perUnit := 5.0 + (100.0+95.0)*0.001
	wantQty := 100.0 / perUnit
	if math.Abs(got.Quantity-wantQty) > 1e-9 {
		t.Fatalf("quantity %.8f want %.8f", got.Quantity, wantQty)
	}
	if got.EstimatedStopRisk > 100.0000001 {
		t.Fatalf("risk exceeds budget: %+v", got)
	}

	in.MaxLeverage = 0.1
	got, err = SizePosition(in, SizeFixedRisk)
	if err != nil {
		t.Fatal(err)
	}
	if got.BindingConstraint != "max_leverage" || math.Abs(got.Notional-1000) > 1e-9 {
		t.Fatalf("leverage cap not applied: %+v", got)
	}
}

func TestCompareSizingArms(t *testing.T) {
	in := SizingInput{
		Equity: 10000, EntryPrice: 100, StopPrice: 95, FixedNotional: 1000,
		RiskFraction: 0.01, VolatilityFraction: 0.02, TargetVolFraction: 0.01,
		CurrentOpenRisk: 20, MaxPortfolioRisk: 100, MaxLeverage: 3,
	}
	got, err := CompareSizingArms(in)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 4 {
		t.Fatalf("got %d arms, want 4", len(got))
	}
	for _, candidate := range got {
		if candidate.Result.Quantity <= 0 || candidate.Result.Notional <= 0 {
			t.Fatalf("invalid candidate: %+v", candidate)
		}
	}
}

func TestLedgerLifecycleFIFOAndMarkToMarket(t *testing.T) {
	l, err := NewLedger(10000)
	if err != nil {
		t.Fatal(err)
	}
	apply := func(e Event) EventResult {
		t.Helper()
		r, err := l.Apply(e)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	apply(Event{ID:"e1", Kind:EventEntry, TimestampMS:1000, DataCutoffMS:900, Instrument:"BTCUSDT", Side:domain.Long, TrancheID:"t1", Quantity:1, Price:100, StopPrice:95, Fee:1, Reason:"test entry"})
	apply(Event{ID:"e2", Kind:EventAdd, TimestampMS:2000, DataCutoffMS:1900, Instrument:"BTCUSDT", Side:domain.Long, TrancheID:"t2", Quantity:0.5, Price:105, StopPrice:100, Fee:0.5, Reason:"test add"})
	reduced := apply(Event{ID:"e3", Kind:EventReduce, TimestampMS:3000, DataCutoffMS:2900, Instrument:"BTCUSDT", Quantity:0.5, Price:110, Fee:0.5, Reason:"partial reduction"})
	if math.Abs(reduced.RealizedPnL-5) > 1e-9 {
		t.Fatalf("FIFO realized PnL %.8f want 5", reduced.RealizedPnL)
	}
	if math.Abs(reduced.PositionQty-1) > 1e-9 || math.Abs(reduced.OpenRisk-5) > 1e-9 {
		t.Fatalf("unexpected remaining position: %+v", reduced)
	}
	apply(Event{ID:"e4", Kind:EventStopUpdate, TimestampMS:4000, DataCutoffMS:3900, Instrument:"BTCUSDT", TrancheID:"t1", Price:110, StopPrice:98, Reason:"raise protective stop"})
	equity, err := l.MarkToMarket(110)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(equity-10010.5) > 1e-9 {
		t.Fatalf("equity %.8f want 10010.5", equity)
	}
	if err := l.Position.Validate(); err != nil {
		t.Fatal(err)
	}
	if _, err := l.Digest(); err != nil {
		t.Fatal(err)
	}
}

func TestLedgerRejectsLookaheadDuplicateAndUnsafeStop(t *testing.T) {
	l, _ := NewLedger(1000)
	bad := Event{ID:"x", Kind:EventEntry, TimestampMS:1000, DataCutoffMS:1001, Instrument:"BTCUSDT", Side:domain.Long, TrancheID:"t1", Quantity:1, Price:100, StopPrice:95, Reason:"bad cutoff"}
	if _, err := l.Apply(bad); err == nil {
		t.Fatal("expected future data cutoff rejection")
	}
	good := bad
	good.DataCutoffMS = 900
	if _, err := l.Apply(good); err != nil {
		t.Fatal(err)
	}
	if _, err := l.Apply(good); err == nil {
		t.Fatal("expected duplicate event rejection")
	}
	if _, err := l.Apply(Event{ID:"x2", Kind:EventStopUpdate, TimestampMS:2000, DataCutoffMS:1900, Instrument:"BTCUSDT", TrancheID:"t1", Price:100, StopPrice:94, Reason:"loosen stop"}); err == nil {
		t.Fatal("expected long stop loosening rejection")
	}
}

func TestShortStopRiskAndExit(t *testing.T) {
	l, _ := NewLedger(5000)
	_, err := l.Apply(Event{ID:"s1", Kind:EventEntry, TimestampMS:1000, DataCutoffMS:900, Instrument:"BTCUSDT", Side:domain.Short, TrancheID:"short-1", Quantity:2, Price:100, StopPrice:105, Reason:"short entry"})
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(l.Position.OpenRisk()-10) > 1e-9 {
		t.Fatalf("short open risk %.8f want 10", l.Position.OpenRisk())
	}
	_, err = l.Apply(Event{ID:"s2", Kind:EventExit, TimestampMS:2000, DataCutoffMS:1900, Instrument:"BTCUSDT", Quantity:2, Price:90, Reason:"full exit"})
	if err != nil {
		t.Fatal(err)
	}
	if l.Position.Quantity() != 0 || l.Position.Side != domain.Flat {
		t.Fatalf("position not flat: %+v", l.Position)
	}
	if math.Abs(l.Cash-5020) > 1e-9 {
		t.Fatalf("cash %.8f want 5020", l.Cash)
	}
}

func TestCalculateMetrics(t *testing.T) {
	got, err := CalculateMetrics(100, []EquityPoint{
		{TimestampMS:1000, Equity:120},
		{TimestampMS:2000, Equity:90},
		{TimestampMS:3000, Equity:108},
	})
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(got.NetReturn-0.08) > 1e-9 || math.Abs(got.MaxDrawdown-0.25) > 1e-9 {
		t.Fatalf("unexpected metrics: %+v", got)
	}
	if got.DrawdownPeakMS != 1000 || got.DrawdownTroughMS != 2000 {
		t.Fatalf("unexpected drawdown timestamps: %+v", got)
	}
}
