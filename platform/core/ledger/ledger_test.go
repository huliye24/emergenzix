package ledger

import (
	"errors"
	"math"
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func close(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestLongFillAndEquity(t *testing.T) {
	b, err := NewBook(71)
	if err != nil {
		t.Fatal(err)
	}
	if err := b.ApplyFill(domain.Fill{OrderID: "o1", Instrument: "BTCUSDT", Side: domain.Long, Qty: 1, Price: 100, Fee: 0.05}); err != nil {
		t.Fatal(err)
	}
	if !close(b.Cash, -29.05) || b.Fees != 0.05 {
		t.Fatalf("cash=%v fees=%v", b.Cash, b.Fees)
	}
	eq, err := b.Equity(map[string]float64{"BTCUSDT": 110})
	if err != nil {
		t.Fatal(err)
	}
	if !close(eq, 80.95) {
		t.Fatalf("equity=%v", eq)
	}
}

func TestShortPartialCloseAndFlip(t *testing.T) {
	b, _ := NewBook(71)
	_ = b.ApplyFill(domain.Fill{OrderID: "s1", Instrument: "ETHUSDT", Side: domain.Short, Qty: 2, Price: 100, Fee: 0})
	_ = b.ApplyFill(domain.Fill{OrderID: "s2", Instrument: "ETHUSDT", Side: domain.Long, Qty: 1, Price: 90, Fee: 0})
	if !close(b.RealizedPnL, 10) {
		t.Fatalf("realized=%v want 10", b.RealizedPnL)
	}
	pos := b.Positions["ETHUSDT"]
	if !close(pos.Qty, -1) || !close(pos.AvgEntry, 100) {
		t.Fatalf("position=%+v", pos)
	}
	// Flip the remaining short by buying two more.
	_ = b.ApplyFill(domain.Fill{OrderID: "s3", Instrument: "ETHUSDT", Side: domain.Long, Qty: 2, Price: 95, Fee: 0})
	pos = b.Positions["ETHUSDT"]
	if !close(pos.Qty, 1) || !close(pos.AvgEntry, 95) {
		t.Fatalf("flipped position=%+v", pos)
	}
}

func TestDuplicateOrderIDRejected(t *testing.T) {
	b, _ := NewBook(71)
	f := domain.Fill{OrderID: "dup", Instrument: "BTCUSDT", Side: domain.Long, Qty: 1, Price: 100}
	if err := b.ApplyFill(f); err != nil {
		t.Fatal(err)
	}
	if err := b.ApplyFill(f); !errors.Is(err, ErrDuplicateFill) {
		t.Fatalf("expected duplicate error, got %v", err)
	}
}

func TestInvalidFillAndMissingPrice(t *testing.T) {
	b, _ := NewBook(71)
	for _, f := range []domain.Fill{
		{Instrument: "BTCUSDT", Side: domain.Long, Qty: 0, Price: 100},
		{Instrument: "BTCUSDT", Side: domain.Long, Qty: 1, Price: 0},
		{Instrument: "BTCUSDT", Side: domain.Flat, Qty: 1, Price: 100},
		{Instrument: "BTCUSDT", Side: domain.Long, Qty: 1, Price: 100, Fee: -1},
	} {
		if err := b.ApplyFill(f); !errors.Is(err, ErrInvalidFill) {
			t.Fatalf("expected invalid fill for %+v, got %v", f, err)
		}
	}
	_ = b.ApplyFill(domain.Fill{Instrument: "BTCUSDT", Side: domain.Long, Qty: 1, Price: 100})
	if _, err := b.Equity(map[string]float64{}); !errors.Is(err, ErrMissingPrice) {
		t.Fatalf("expected missing price, got %v", err)
	}
}

func TestTrancheBookUniqueAndOpenRisk(t *testing.T) {
	tb := NewTrancheBook()
	tr := domain.Tranche{ID: "t1", Instrument: "BTCUSDT", Side: domain.Short, Entry: 100, Stop: 105, Qty: -2}
	if err := tb.Add(tr); err != nil {
		t.Fatal(err)
	}
	if err := tb.Add(tr); err == nil {
		t.Fatal("duplicate tranche id must fail")
	}
	if !close(tb.OpenRisk(), 10) {
		t.Fatalf("open risk=%v", tb.OpenRisk())
	}
	if _, err := tb.Remove("missing"); err == nil {
		t.Fatal("missing tranche must fail")
	}
	if _, ok := tb.Get("t1"); !ok {
		t.Fatal("tranche not found")
	}
}
