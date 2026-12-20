package risk

import (
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func engine(t *testing.T) *Engine {
	t.Helper()
	e, err := New(DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func TestApproveShortETHProbe(t *testing.T) {
	e := engine(t)
	d := e.ApproveTranche(Request{
		Instrument: "ETHUSDT", Side: domain.Short, Entry: 1543.97, Stop: 1643.57,
		RiskUSDT: 5, EquityUSDT: 71,
	})
	if !d.Approved {
		t.Fatalf("expected approval: %+v", d)
	}
	if d.RiskUSDT != 5 || d.Qty <= 0 || d.NotionalUSDT <= 0 {
		t.Fatalf("bad decision: %+v", d)
	}
}

func TestRejectWrongStopSide(t *testing.T) {
	e := engine(t)
	d := e.ApproveTranche(Request{
		Instrument: "BTCUSDT", Side: domain.Long, Entry: 100, Stop: 105,
		RiskUSDT: 5, EquityUSDT: 71,
	})
	if d.Approved {
		t.Fatal("long stop above entry must be rejected")
	}
}

func TestRiskBudgetAndMaxTranches(t *testing.T) {
	e := engine(t)
	existing := make([]domain.Tranche, 0, 4)
	for i := 0; i < 4; i++ {
		existing = append(existing, domain.Tranche{
			Instrument: "BTCUSDT", Side: domain.Long, Entry: 100, Stop: 95, Qty: 1, RiskUSDT: 5,
		})
	}
	if got := e.OpenRisk(existing); got < 19.999 || got > 20.001 {
		t.Fatalf("open risk=%v", got)
	}
	d := e.ApproveTranche(Request{
		Instrument: "BTCUSDT", Side: domain.Long, Entry: 100, Stop: 95,
		RiskUSDT: 5, EquityUSDT: 71, Existing: existing,
	})
	if d.Approved || d.Reason == "" {
		t.Fatalf("fifth tranche must be rejected: %+v", d)
	}
}

func TestCumulativeLossHalt(t *testing.T) {
	e := engine(t)
	d := e.ApproveTranche(Request{
		Instrument: "BTCUSDT", Side: domain.Long, Entry: 100, Stop: 95,
		RiskUSDT: 5, EquityUSDT: 51,
	})
	if d.Approved || !d.Halted {
		t.Fatalf("expected halted at 51usdt equity: %+v", d)
	}
}

func TestLeverageCapRejectsTinyStop(t *testing.T) {
	e := engine(t)
	d := e.ApproveTranche(Request{
		Instrument: "BTCUSDT", Side: domain.Short, Entry: 100, Stop: 100.1,
		RiskUSDT: 5, EquityUSDT: 71,
	})
	if d.Approved {
		t.Fatalf("leveraged notional must be rejected: %+v", d)
	}
}

func TestUnsupportedInstrument(t *testing.T) {
	e := engine(t)
	d := e.ApproveTranche(Request{
		Instrument: "AMDUSDT", Side: domain.Long, Entry: 100, Stop: 95,
		RiskUSDT: 5, EquityUSDT: 71,
	})
	if d.Approved {
		t.Fatalf("unsupported instrument must fail closed: %+v", d)
	}
}
