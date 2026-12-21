package risk

import (
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func TestApproveTrancheRejects(t *testing.T) {
	e, err := New(DefaultConfig())
	if err != nil {
		t.Fatalf("could not create engine: %v", err)
	}

	base := Request{
		Instrument: "ETHUSDT",
		Side:       domain.Short,
		Entry:      1543.97,
		Stop:       1643.57,
		RiskUSDT:   5,
		EquityUSDT: 71,
	}

	tests := []struct {
		name string
		req  Request
	}{
		{"Flat side rejected", func() Request { r := base; r.Side = domain.Flat; return r }()},
		{"Entry <= 0 rejected", func() Request { r := base; r.Entry = 0; return r }()},
		{"Stop <= 0 rejected", func() Request { r := base; r.Stop = 0; return r }()},
		{"Long with stop >= entry rejected", func() Request { r := base; r.Side = domain.Long; r.Entry = 100; r.Stop = 105; return r }()},
		{"Short with stop <= entry rejected", func() Request { r := base; r.Side = domain.Short; r.Entry = 100; r.Stop = 95; return r }()},
		{"Risk <= 0 rejected", func() Request { r := base; r.RiskUSDT = 0; return r }()},
		{"Risk > tranche risk rejected", func() Request { r := base; r.RiskUSDT = 6; return r }()},
		{"Existing tranche count at max rejected", func() Request { r := base; r.Existing = make([]domain.Tranche, 4); return r }()},
		{"Unsupported instrument rejected", func() Request { r := base; r.Instrument = "AMDUSDT"; return r }()},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			decision := e.ApproveTranche(tt.req)
			if decision.Approved {
				t.Fatalf("expected rejection, got approval: %+v", decision)
			}
			if decision.Reason == "" {
				t.Fatalf("expected non-empty reason for %s", tt.name)
			}
		})
	}
}
