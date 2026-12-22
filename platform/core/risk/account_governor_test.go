package risk

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
	"testing"
)

// helper to create a request.
func makeRequest(instrument string, side domain.Side, entry, stop, risk float64) Request {
	return Request{
		Instrument: instrument,
		Side:       side,
		Entry:      entry,
		Stop:       stop,
		RiskUSDT:   risk,
		EquityUSDT: 1000,
		Existing:   []domain.Tranche{},
	}
}

func TestAccountGovernance(t *testing.T) {
	cfg := DefaultConfig()
	cfg.TotalRiskUSDT = 20
	cfg.TrancheRiskUSDT = 10
	cfg.CapitalUSDT = 71
	cfg.CumulativeLossUSDT = 70

	gov, err := NewAccountRiskGovernor("acc1", 1000, cfg)
	if err != nil {
		t.Fatalf("init err: %v", err)
	}

	reqA1 := makeRequest("BTCUSDT", domain.Long, 500, 480, 10)
	rA1 := gov.Approve("stratA", reqA1)
	if !rA1.Approved {
		t.Fatalf("expected approval, got reject: %v", rA1.Reason)
	}

	reqB1 := makeRequest("ETHUSDT", domain.Short, 200, 210, 10)
	rB1 := gov.Approve("stratB", reqB1)
	if !rB1.Approved {
		t.Fatalf("expected approval, got reject: %v", rB1.Reason)
	}

	reqA2 := makeRequest("BTCUSDT", domain.Long, 550, 530, 1)
	rA2 := gov.Approve("stratA", reqA2)
	if rA2.Approved {
		t.Fatalf("expected rejection due to total risk exceeded, got approved")
	}
}

func TestDuplicateTrancheDenial(t *testing.T) {
	cfg := DefaultConfig()
	cfg.TotalRiskUSDT = 20
	cfg.TrancheRiskUSDT = 10
	cfg.CapitalUSDT = 71
	cfg.CumulativeLossUSDT = 70

	gov, _ := NewAccountRiskGovernor("acc1", 1000, cfg)

	req := makeRequest("BTCUSDT", domain.Long, 500, 480, 5)
	res1 := gov.Approve("stratA", req)
	if !res1.Approved {
		t.Fatalf("first tranche should be approved")
	}

	res2 := gov.Approve("stratA", req)
	if res2.Approved {
		t.Fatalf("second identical tranche should be rejected as duplicate")
	}
}
