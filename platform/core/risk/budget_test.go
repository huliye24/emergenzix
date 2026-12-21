package risk

import (
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func TestBudgetConditions(t *testing.T) {
	e := engine(t)

	baseReq := Request{
		Instrument: "BTCUSDT",
		Side:       domain.Long,
		Entry:      100,
		Stop:       95,
		RiskUSDT:   5,
		EquityUSDT: 71,
	}

	tranches := func(count int) []domain.Tranche {
		ts := make([]domain.Tranche, 0, count)
		for i := 0; i < count; i++ {
			ts = append(ts, domain.Tranche{
				Instrument: "BTCUSDT",
				Side:       domain.Long,
				Entry:      100,
				Stop:       95,
				Qty:        1,
				RiskUSDT:   5,
			})
		}
		return ts
	}

	tests := []struct {
		name        string
		existing    []domain.Tranche
		req         Request
		wantApprove bool
		wantHalt    bool
	}{
		{
			name:        "shared open risk accepted",
			existing:    tranches(3),
			req:         baseReq,
			wantApprove: true,
		},
		{
			name:     "shared open risk rejected due to total risk",
			existing: tranches(3),
			req: func() Request {
				r := baseReq
				r.RiskUSDT = 6
				return r
			}(),
			wantApprove: false,
		},
		{
			name:        "max tranches reached",
			existing:    tranches(4),
			req:         baseReq,
			wantApprove: false,
		},
		{
			name:     "cumulative loss halts at Equity <= 51",
			existing: []domain.Tranche{},
			req: func() Request {
				r := baseReq
				r.EquityUSDT = 51
				return r
			}(),
			wantApprove: false,
			wantHalt:    true,
		},
		{
			name:     "boundary Equity 51.01 accepted",
			existing: []domain.Tranche{},
			req: func() Request {
				r := baseReq
				r.EquityUSDT = 51.01
				return r
			}(),
			wantApprove: true,
		},
		{
			name:        "valid equity 71 accepted",
			existing:    []domain.Tranche{},
			req:         baseReq,
			wantApprove: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			d := e.ApproveTranche(Request{
				Instrument: tc.req.Instrument,
				Side:       tc.req.Side,
				Entry:      tc.req.Entry,
				Stop:       tc.req.Stop,
				RiskUSDT:   tc.req.RiskUSDT,
				EquityUSDT: tc.req.EquityUSDT,
				Existing:   tc.existing,
			})
			if d.Approved != tc.wantApprove {
				t.Fatalf("expected Approved=%v, got %+v", tc.wantApprove, d)
			}
			if d.Halted != tc.wantHalt {
				t.Fatalf("expected Halted=%v, got %+v", tc.wantHalt, d)
			}
			if !tc.wantApprove && d.Reason == "" {
				t.Fatalf("rejection should have a reason: %+v", d)
			}
		})
	}
}
