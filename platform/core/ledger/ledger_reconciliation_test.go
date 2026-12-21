package ledger

import (
	"errors"
	"math"
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func TestGoldenLongAccountReconciliation(t *testing.T) {
	b, err := NewBook(1000)
	if err != nil {
		t.Fatal(err)
	}
	if err := b.ApplyFill(domain.Fill{
		OrderID: "buy-1", Instrument: "BTCUSDT", Side: domain.Long,
		Qty: 1, Price: 100, Fee: 0.10,
	}); err != nil {
		t.Fatal(err)
	}
	if err := b.ApplyFill(domain.Fill{
		OrderID: "sell-1", Instrument: "BTCUSDT", Side: domain.Short,
		Qty: 1, Price: 120, Fee: 0.12,
	}); err != nil {
		t.Fatal(err)
	}
	if math.Abs(b.Cash-1019.78) > 1e-9 {
		t.Fatalf("cash=%v want 1019.78", b.Cash)
	}
	if math.Abs(b.RealizedPnL-20) > 1e-9 {
		t.Fatalf("realized=%v want 20", b.RealizedPnL)
	}
	if math.Abs(b.Fees-0.22) > 1e-9 {
		t.Fatalf("fees=%v want 0.22", b.Fees)
	}
	if len(b.Positions) != 0 {
		t.Fatalf("flat account has positions: %+v", b.Positions)
	}
	equity, err := b.Equity(map[string]float64{"BTCUSDT": 120})
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(equity-1019.78) > 1e-9 {
		t.Fatalf("equity=%v want 1019.78", equity)
	}
	if math.Abs((b.InitialCapital+b.RealizedPnL-b.Fees)-b.Cash) > 1e-9 {
		t.Fatal("account identity initial+realized-fees != cash")
	}
}

func TestGoldenPartialCloseReconciliation(t *testing.T) {
	b, err := NewBook(1000)
	if err != nil {
		t.Fatal(err)
	}
	_ = b.ApplyFill(domain.Fill{OrderID: "b1", Instrument: "ETHUSDT", Side: domain.Long, Qty: 2, Price: 100, Fee: 0.2})
	_ = b.ApplyFill(domain.Fill{OrderID: "s1", Instrument: "ETHUSDT", Side: domain.Short, Qty: 1, Price: 110, Fee: 0.11})
	pos := b.Positions["ETHUSDT"]
	if pos.Qty != 1 || math.Abs(pos.AvgEntry-100) > 1e-9 {
		t.Fatalf("partial position=%+v", pos)
	}
	if math.Abs(b.RealizedPnL-10) > 1e-9 {
		t.Fatalf("realized=%v want 10", b.RealizedPnL)
	}
	equity, err := b.Equity(map[string]float64{"ETHUSDT": 110})
	if err != nil {
		t.Fatal(err)
	}
	want := 1000.0 + 10.0 - 0.31 + 10.0
	if math.Abs(equity-want) > 1e-9 {
		t.Fatalf("equity=%v want %v", equity, want)
	}
}

func TestGoldenDuplicateFillDoesNotMutate(t *testing.T) {
	b, err := NewBook(100)
	if err != nil {
		t.Fatal(err)
	}
	fill := domain.Fill{OrderID: "idem-1", Instrument: "BTCUSDT", Side: domain.Long, Qty: 1, Price: 10, Fee: 0.01}
	if err := b.ApplyFill(fill); err != nil {
		t.Fatal(err)
	}
	cash, fees, realized, fills := b.Cash, b.Fees, b.RealizedPnL, len(b.Fills)
	if err := b.ApplyFill(fill); !errors.Is(err, ErrDuplicateFill) {
		t.Fatalf("want duplicate error, got %v", err)
	}
	if b.Cash != cash || b.Fees != fees || b.RealizedPnL != realized || len(b.Fills) != fills {
		t.Fatal("duplicate fill mutated ledger state")
	}
}

func TestGoldenMissingMarkFailsClosed(t *testing.T) {
	b, err := NewBook(100)
	if err != nil {
		t.Fatal(err)
	}
	_ = b.ApplyFill(domain.Fill{Instrument: "BTCUSDT", Side: domain.Long, Qty: 1, Price: 10})
	if _, err := b.Equity(map[string]float64{"ETHUSDT": 10}); !errors.Is(err, ErrMissingPrice) {
		t.Fatalf("want missing mark error, got %v", err)
	}
}
