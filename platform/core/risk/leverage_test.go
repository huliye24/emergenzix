package risk

import (
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

// helper builds a request with the given instrument and stop distance.
func buildRequest(instrument string, side domain.Side, dist float64) Request {
	// Choose an entry that keeps the calculations simple.
	entry := 100.0
	stop := entry
	if side == domain.Long {
		stop = entry - dist
	} else {
		stop = entry + dist
	}
	return Request{
		Instrument: instrument,
		Side:       side,
		Entry:      entry,
		Stop:       stop,
		RiskUSDT:   5.0,  // within per‑tranche risk
		EquityUSDT: 71.0, // above equity halt threshold
		Existing:   nil,
	}
}

// TestLeverage checks core leverage logic for supported and unsupported instruments.
func TestLeverage(t *testing.T) {
	e := engine(t)
	cfg := e.Config()
	tests := []struct {
		name           string
		instrument     string
		side           domain.Side
		dist           float64
		expectApproved bool
		maxNotional    float64
	}{
		// Supported BTC – ok.
		{"BTC supported", "BTCUSDT", domain.Long, 5, true, cfg.CapitalUSDT * cfg.BTCMaxLeverage},
		// Supported ETH – ok.
		{"ETH supported", "ETHUSDT", domain.Long, 5, true, cfg.CapitalUSDT * cfg.ETHMaxLeverage},
		// Unsupported instrument – reject.
		{"Unsupported", "AMDUSDT", domain.Long, 5, false, 0},
		// BTC notional above cap – reject.
		{"BTC over cap", "BTCUSDT", domain.Long, 0.3505, false, cfg.CapitalUSDT * cfg.BTCMaxLeverage},
		// ETH notional just within cap – accept.
		{"ETH just within", "ETHUSDT", domain.Long, 0.47, true, cfg.CapitalUSDT * cfg.ETHMaxLeverage},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := buildRequest(tc.instrument, tc.side, tc.dist)
			d := e.ApproveTranche(req)
			if d.Approved != tc.expectApproved {
				t.Fatalf("%s: expected approved=%v, got %+v", tc.name, tc.expectApproved, d)
			}
			if tc.expectApproved && d.Reason != "" {
				t.Fatalf("%s: expected no reason, got %q", tc.name, d.Reason)
			}
			if !tc.expectApproved && d.Reason == "" {
				t.Fatalf("%s: expected a rejection reason", tc.name)
			}
			if tc.expectApproved {
				if d.NotionalUSDT > tc.maxNotional+1e-9 {
					t.Fatalf("%s: notional %.4f exceeds cap %.4f", tc.name, d.NotionalUSDT, tc.maxNotional)
				}
			}
		})
	}
}

// TestLeverageRejectionScenarios guards against accidental pass‑through.
func TestLeverageRejection(t *testing.T) {
	e := engine(t)
	// An instrument not listed should fail early.
	req := Request{Instrument: "GMEUSDT", Side: domain.Long, Entry: 100, Stop: 95, RiskUSDT: 5, EquityUSDT: 71}
	d := e.ApproveTranche(req)
	if d.Approved {
		t.Fatalf("unsupported instrument passed: %+v", d)
	}
	// Notional exactly at cap is allowed; just exceeding should be rejected.
	// Create a request that yields notional slightly greater than cap.
	capNotional := e.Config().CapitalUSDT * e.Config().BTCMaxLeverage
	entry := 100.0
	// Determine distance to achieve risk 5 and notional = cap * 1.001.
	desiredNotional := capNotional * 1.001
	dist := 5 * entry / desiredNotional
	req = Request{Instrument: "BTCUSDT", Side: domain.Long, Entry: entry, Stop: entry - dist, RiskUSDT: 5, EquityUSDT: 71}
	d = e.ApproveTranche(req)
	if d.Approved {
		t.Fatalf("notional over cap should be rejected: %+v", d)
	}
}
