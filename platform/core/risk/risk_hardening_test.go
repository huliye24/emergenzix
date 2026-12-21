package risk

import (
	"math"
	"strings"
	"sync"
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func hardeningEngine(t *testing.T, mutate func(*Config)) *Engine {
	t.Helper()
	cfg := DefaultConfig()
	if mutate != nil {
		mutate(&cfg)
	}
	e, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func TestHardeningPerTrancheRisk(t *testing.T) {
	e := hardeningEngine(t, nil)
	d := e.ApproveTranche(Request{
		Instrument: "BTCUSDT", Side: domain.Long, Entry: 300, Stop: 200,
		RiskUSDT: 6, EquityUSDT: 80,
	})
	if d.Approved || !strings.Contains(d.Reason, "exceeds per-tranche risk") {
		t.Fatalf("expected per-tranche rejection: %+v", d)
	}
}

func TestHardeningSharedRisk(t *testing.T) {
	e := hardeningEngine(t, nil)
	existing := []domain.Tranche{{
		Instrument: "BTCUSDT", Side: domain.Long, Entry: 550, Stop: 500, Qty: 0.36,
	}}
	if got := e.OpenRisk(existing); math.Abs(got-18) > 1e-9 {
		t.Fatalf("test fixture open risk=%v, want 18", got)
	}
	d := e.ApproveTranche(Request{
		Instrument: "BTCUSDT", Side: domain.Long, Entry: 300, Stop: 200,
		RiskUSDT: 5, EquityUSDT: 80, Existing: existing,
	})
	if d.Approved || !strings.Contains(d.Reason, "shared risk 18.00 + 5.00 exceeds 20.00") {
		t.Fatalf("expected shared-risk rejection: %+v", d)
	}
}

func TestHardeningCumulativeLossHalt(t *testing.T) {
	e := hardeningEngine(t, func(c *Config) { c.CumulativeLossUSDT = 10 })
	d := e.ApproveTranche(Request{
		Instrument: "BTCUSDT", Side: domain.Long, Entry: 300, Stop: 200,
		RiskUSDT: 5, EquityUSDT: 60,
	})
	if d.Approved || !d.Halted {
		t.Fatalf("expected loss-cap halt: %+v", d)
	}
}

func TestHardeningLeverageCap(t *testing.T) {
	e := hardeningEngine(t, func(c *Config) { c.BTCMaxLeverage = 1 })
	d := e.ApproveTranche(Request{
		Instrument: "BTCUSDT", Side: domain.Long, Entry: 300, Stop: 299.9,
		RiskUSDT: 5, EquityUSDT: 80,
	})
	if d.Approved || !strings.Contains(d.Reason, "exceeds leverage cap") {
		t.Fatalf("expected leverage-cap rejection: %+v", d)
	}
}

func TestHardeningApprovalInvariants(t *testing.T) {
	e := hardeningEngine(t, nil)
	d := e.ApproveTranche(Request{
		Instrument: "BTCUSDT", Side: domain.Long, Entry: 300, Stop: 200,
		RiskUSDT: 4, EquityUSDT: 80,
	})
	if !d.Approved {
		t.Fatalf("expected approval: %+v", d)
	}
	if d.Qty <= 0 || d.NotionalUSDT <= 0 || d.RiskUSDT <= 0 {
		t.Fatalf("invalid approved quantities: %+v", d)
	}
	if d.NotionalUSDT > d.MaxNotional+1e-9 {
		t.Fatalf("approved notional exceeds max: %+v", d)
	}
}

func TestHardeningConcurrentApprove(t *testing.T) {
	e := hardeningEngine(t, nil)
	var wg sync.WaitGroup
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				side := domain.Long
				if (n+j)%2 == 0 {
					side = domain.Short
				}
				entry, stop := 100.0+float64((n+j)%50), 95.0+float64((n+j)%50)
				if side == domain.Short {
					entry, stop = stop, entry
				}
				_ = e.ApproveTranche(Request{
					Instrument: "BTCUSDT", Side: side, Entry: entry, Stop: stop,
					RiskUSDT: 5, EquityUSDT: 80,
				})
			}
		}(i)
	}
	wg.Wait()
}

func FuzzApproveTrancheHardening(f *testing.F) {
	f.Add(100.0, 95.0, 5.0, 80.0, true)
	f.Add(100.0, 105.0, 5.0, 80.0, false)
	f.Fuzz(func(t *testing.T, entry, stop, risk, equity float64, long bool) {
		e := hardeningEngine(t, nil)
		side := domain.Short
		if long {
			side = domain.Long
		}
		d := e.ApproveTranche(Request{
			Instrument: "BTCUSDT", Side: side, Entry: entry, Stop: stop,
			RiskUSDT: risk, EquityUSDT: equity,
		})
		if d.Approved {
			if math.IsNaN(d.Qty) || math.IsInf(d.Qty, 0) || d.Qty <= 0 {
				t.Fatalf("bad qty: %+v", d)
			}
			if math.IsNaN(d.NotionalUSDT) || d.NotionalUSDT > d.MaxNotional+1e-9 {
				t.Fatalf("bad notional: %+v", d)
			}
		} else if !d.Halted && d.Reason == "" {
			t.Fatalf("rejection must have a reason: %+v", d)
		}
	})
}
