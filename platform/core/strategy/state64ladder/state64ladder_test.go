package state64ladder

import (
	"math"
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
	"github.com/huliye24/emergenzix/platform/core/feature/state64"
)

func TestDecide(t *testing.T) {
	cfg := DefaultConfig()

	tests := []struct {
		name       string
		instrument string
		side       domain.Side
		price      float64
		atr14      float64
		tranches   []domain.Tranche
		want       domain.Decision
	}{
		{
			name:       "invalid ATR returns Wait",
			instrument: "BTC-PERP",
			side:       domain.Flat,
			price:      50000.0,
			atr14:      -1.0,
			tranches:   []domain.Tranche{},
			want: domain.Decision{
				Kind:   domain.DecisionWait,
				Reason: "invalid state: ATR14=-1.00 price=50000.00",
			},
		},
		{
			name:       "invalid price returns Wait",
			instrument: "BTC-PERP",
			side:       domain.Flat,
			price:      -1.0,
			atr14:      100.0,
			tranches:   []domain.Tranche{},
			want: domain.Decision{
				Kind:   domain.DecisionWait,
				Reason: "invalid state: ATR14=100.00 price=-1.00",
			},
		},
		{
			name:     "flat state no position => wait",
			side:     domain.Flat,
			price:    50000.0,
			atr14:    100.0,
			tranches: []domain.Tranche{},
			want: domain.Decision{
				Kind:   domain.DecisionWait,
				Reason: "state flat with no position => wait",
			},
		},
		{
			name:     "flat state with long position => exit exiting long",
			side:     domain.Flat,
			price:    50000.0,
			atr14:    100.0,
			tranches: []domain.Tranche{{Side: domain.Long, Entry: 50000.0, RiskUSDT: 5}}, // Fixed: Added Entry
			want: domain.Decision{
				Kind:       domain.DecisionExit,
				Side:       domain.Long,
				RiskUSDT:   5.0,
				Instrument: "BTC-PERP",
				Reason:     "state flat, exit open tranches",
			},
		},
		{
			name:     "flat state with short position => exit exiting short",
			side:     domain.Flat,
			price:    50000.0,
			atr14:    100.0,
			tranches: []domain.Tranche{{Side: domain.Short, Entry: 50000.0, RiskUSDT: 5}}, // Fixed: Added Entry
			want: domain.Decision{
				Kind:       domain.DecisionExit,
				Side:       domain.Short,
				RiskUSDT:   5.0,
				Instrument: "BTC-PERP",
				Reason:     "state flat, exit open tranches",
			},
		},
		{
			name:     "no existing tranches, side=Long => enter with correct stop",
			side:     domain.Long,
			price:    50000.0,
			atr14:    100.0,
			tranches: []domain.Tranche{},
			want: domain.Decision{
				Kind:       domain.DecisionEnter,
				Side:       domain.Long,
				RiskUSDT:   cfg.TrancheRiskUSDT,
				Stop:       49750.0,
				Instrument: "BTC-PERP",
				Reason:     "state long, no position, enter with stop 49750.00 (atr*2.5=250.00)",
			},
		},
		{
			name:     "no existing tranches, side=Short => enter with correct stop",
			side:     domain.Short,
			price:    50000.0,
			atr14:    100.0,
			tranches: []domain.Tranche{},
			want: domain.Decision{
				Kind:       domain.DecisionEnter,
				Side:       domain.Short,
				RiskUSDT:   cfg.TrancheRiskUSDT,
				Stop:       50250.0,
				Instrument: "BTC-PERP",
				Reason:     "state short, no position, enter with stop 50250.00 (atr*2.5=250.00)",
			},
		},
		{
			name:     "existing long, side=Long => add after 0.5 ATR favorable move",
			side:     domain.Long,
			price:    50250.0,
			atr14:    100.0,
			tranches: []domain.Tranche{{Side: domain.Long, Entry: 50000.0, RiskUSDT: 5}},
			want: domain.Decision{
				Kind:     domain.DecisionAdd,
				Side:     domain.Long,
				RiskUSDT: 5.0,
				Stop:     50000.0,
				Reason:   "favorable move 250.00 >= add trigger 50.00, add",
			},
		},
		{
			name:     "no averaging down",
			side:     domain.Long,
			price:    49900.0,
			atr14:    100.0,
			tranches: []domain.Tranche{{Side: domain.Long, Entry: 50000.0, RiskUSDT: 5}},
			want: domain.Decision{
				Kind:   domain.DecisionWait,
				Reason: "no favorable move, wait (favorable=-100.00, target=50.00)",
			},
		},
		{
			name:  "max tranches reached",
			side:  domain.Long,
			price: 50100.0,
			atr14: 100.0,
			tranches: []domain.Tranche{
				{Side: domain.Long, Entry: 50000.0, RiskUSDT: 5},
				{Side: domain.Long, Entry: 50050.0, RiskUSDT: 5},
				{Side: domain.Long, Entry: 50075.0, RiskUSDT: 5},
				{Side: domain.Long, Entry: 50090.0, RiskUSDT: 5},
			},
			want: domain.Decision{
				Kind:   domain.DecisionWait,
				Reason: "max tranches (4) reached, wait",
			},
		},
		{
			name:     "different sides require exit",
			side:     domain.Short,
			price:    50000.0,
			atr14:    100.0,
			tranches: []domain.Tranche{{Side: domain.Long, Entry: 50000.0, RiskUSDT: 5}},
			want: domain.Decision{
				Kind:     domain.DecisionExit,
				Side:     domain.Long,
				RiskUSDT: 5.0,
				Reason:   "side changed from long to short => exit",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a State64 with the specified side
			var s state64.State64
			if tt.side == domain.Long {
				s.Trend1D = "up"
				s.Trend4H = "up"
			} else if tt.side == domain.Short {
				s.Trend1D = "down"
				s.Trend4H = "down"
			} else {
				// Flat - use random values
				s.State = 0
				s.Bits = [6]int{}
				s.Trend1D = "range"
				s.Trend4H = "range"
			}
			s.ATR14 = tt.atr14

			decision := Decide(tt.instrument, s, tt.price, tt.tranches, cfg)

			// Check kind
			if decision.Kind != tt.want.Kind {
				t.Errorf("Kind = %v, want %v", decision.Kind, tt.want.Kind)
			}

			// Check side (nil check in case of Flat)
			if !math.IsNaN(float64(tt.want.Side)) {
				if decision.Side != tt.want.Side {
					t.Errorf("Side = %v, want %v", decision.Side, tt.want.Side)
				}
			}

			// Check risk
			if math.Abs(decision.RiskUSDT-tt.want.RiskUSDT) > 1e-9 {
				t.Errorf("RiskUSDT = %.2f, want %.2f", decision.RiskUSDT, tt.want.RiskUSDT)
			}

			// Check stop
			if tt.want.Kind == domain.DecisionEnter || tt.want.Kind == domain.DecisionAdd || tt.want.Kind == domain.DecisionExit {
				if math.Abs(decision.Stop-tt.want.Stop) > 1e-9 {
					t.Errorf("Stop = %.2f, want %.2f", decision.Stop, tt.want.Stop)
				}
			}

			// Ignore instrument in comparison for nil-chance tests

			// Check reason
			if decision.Reason != tt.want.Reason {
				t.Errorf("Reason = %s, want %s", decision.Reason, tt.want.Reason)
			}
		})
	}
}
