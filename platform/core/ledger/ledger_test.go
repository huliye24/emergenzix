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

// Additional tests for rigorous validation
func TestInvalidSideRejected(t *testing.T) {
	b, _ := NewBook(71)
	invalidSide := domain.Side(2)
	f := domain.Fill{Instrument: "BTCUSDT", Side: invalidSide, Qty: 1, Price: 100, Fee: 0}
	if err := b.ApplyFill(f); !errors.Is(err, ErrInvalidFill) {
		t.Fatalf("expected invalid side error, got %v", err)
	}
}

func TestStateUnchangedAfterInvalidFill(t *testing.T) {
	b, _ := NewBook(71)
	_ = b.ApplyFill(domain.Fill{OrderID: "ok1", Instrument: "BTCUSDT", Side: domain.Long, Qty: 1, Price: 100, Fee: 0})
	cashBefore := b.Cash
	feesBefore := b.Fees
	if err := b.ApplyFill(domain.Fill{OrderID: "bad", Instrument: "BTCUSDT", Side: domain.Flat, Qty: 1, Price: 100, Fee: 0}); !errors.Is(err, ErrInvalidFill) {
		t.Fatalf("expected invalid fill error, got %v", err)
	}
	if b.Cash != cashBefore || b.Fees != feesBefore {
		t.Fatalf("state mutated after invalid fill: cash %v, fees %v", b.Cash, b.Fees)
	}
}

func TestOverflowRejectedAndStatePreserved(t *testing.T) {
	b, _ := NewBook(71)
	_ = b.ApplyFill(domain.Fill{OrderID: "ok1", Instrument: "BTCUSDT", Side: domain.Long, Qty: 1, Price: 100, Fee: 0})
	if err := b.ApplyFill(domain.Fill{OrderID: "bad", Instrument: "BTCUSDT", Side: domain.Long, Qty: math.MaxFloat64, Price: 1, Fee: 0}); !errors.Is(err, ErrInvalidFill) {
		t.Fatalf("expected overflow error, got %v", err)
	}
	if b.Cash != -29.0 { // cash after first fill is -29.0
		t.Fatalf("state mutated after overflow fill: cash %v", b.Cash)
	}
}

func TestDuplicateAfterRejectSuccess(t *testing.T) {
	b, _ := NewBook(71)
	f := domain.Fill{OrderID: "dup2", Instrument: "BTCUSDT", Side: domain.Side(2), Qty: 1, Price: 100, Fee: 0}
	if err := b.ApplyFill(f); !errors.Is(err, ErrInvalidFill) {
		t.Fatalf("expected invalid side error, got %v", err)
	}
	// Correct side now
	f.Side = domain.Long
	if err := b.ApplyFill(f); err != nil {
		t.Fatalf("expected success after correcting side, got %v", err)
	}
}

func TestEquityMissingMarkPrice(t *testing.T) {
	b, _ := NewBook(71)
	_ = b.ApplyFill(domain.Fill{OrderID: "ok1", Instrument: "BTCUSDT", Side: domain.Long, Qty: 1, Price: 100, Fee: 0})
	if _, err := b.Equity(map[string]float64{"BTCUSDT": math.NaN()}); !errors.Is(err, ErrMissingPrice) {
		t.Fatalf("expected missing price error, got %v", err)
	}
}

type sumResult struct {
	sum float64
	err error
}

func TestEquityNonfiniteResult(t *testing.T) {
	// Create a book with a large position that leads to nonfinite equity
	b, _ := NewBook(71)
	// Apply large quantity that results in large cash but still finite
	_ = b.ApplyFill(domain.Fill{OrderID: "ok1", Instrument: "BTCUSDT", Side: domain.Long, Qty: 1e308, Price: 1, Fee: 0})
	// Now marker price yields nonfinite equity due to overflow after adding position
	if _, err := b.Equity(map[string]float64{"BTCUSDT": 1e308}); err == nil {
		t.Fatalf("expected nonfinite equity error, got nil")
	}
}

func TestBothSidesLifecycle(t *testing.T) {
	b, err := NewBook(1000)
	if err != nil {
		t.Fatal(err)
	}
	// Long: open, add, reduce, flip, close.
	for _, f := range []domain.Fill{
		{OrderID: "L1", Instrument: "BTCUSDT", Side: domain.Long, Qty: 2, Price: 100},
		{OrderID: "L2", Instrument: "BTCUSDT", Side: domain.Long, Qty: 1, Price: 110},
		{OrderID: "L3", Instrument: "BTCUSDT", Side: domain.Short, Qty: 1, Price: 120},
		{OrderID: "L4", Instrument: "BTCUSDT", Side: domain.Short, Qty: 3, Price: 130},
		{OrderID: "L5", Instrument: "BTCUSDT", Side: domain.Long, Qty: 1, Price: 125},
	} {
		if err := b.ApplyFill(f); err != nil {
			t.Fatalf("long lifecycle %s: %v", f.OrderID, err)
		}
	}
	if _, ok := b.Positions["BTCUSDT"]; ok {
		t.Fatal("long position should be closed")
	}
	if !close(b.RealizedPnL, 75) {
		t.Fatalf("long realized=%v want 75", b.RealizedPnL)
	}
	// Short: open, add, reduce, flip, close.
	b2, err := NewBook(1000)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range []domain.Fill{
		{OrderID: "S1", Instrument: "ETHUSDT", Side: domain.Short, Qty: 2, Price: 100},
		{OrderID: "S2", Instrument: "ETHUSDT", Side: domain.Short, Qty: 1, Price: 90},
		{OrderID: "S3", Instrument: "ETHUSDT", Side: domain.Long, Qty: 1, Price: 80},
		{OrderID: "S4", Instrument: "ETHUSDT", Side: domain.Long, Qty: 3, Price: 85},
		{OrderID: "S5", Instrument: "ETHUSDT", Side: domain.Short, Qty: 1, Price: 80},
	} {
		if err := b2.ApplyFill(f); err != nil {
			t.Fatalf("short lifecycle %s: %v", f.OrderID, err)
		}
	}
	if _, ok := b2.Positions["ETHUSDT"]; ok {
		t.Fatal("short position should be closed")
	}
	if !close(b2.RealizedPnL, 35) {
		t.Fatalf("short realized=%v want 35", b2.RealizedPnL)
	}
}
