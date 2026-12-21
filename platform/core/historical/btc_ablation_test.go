package historical

import (
	"testing"
	"time"
)

// helpers to create events
func evt(arm, symbol string, dir BTCAblationDirection, phase BTCAblationPhase, ts time.Duration) BTCAblationEvent {
	return BTCAblationEvent{Arm: arm, Symbol: symbol, Dir: dir, Phase: phase, Moment: time.Unix(int64(ts)*4*60*60, 0)}
}

func TestBTCAblationEligibility(t *testing.T) {
	tests := []struct {
		name     string
		events   []BTCAblationEvent
		expected bool
	}{
		{
			name:     "B arm valid reinforcement pair",
			events:   []BTCAblationEvent{evt("B", "BTC", BTCAblationDirectionPositive, BTCAblationPhaseReinforcement, 1), evt("B", "BTC", BTCAblationDirectionPositive, BTCAblationPhaseReinforcement, 2)},
			expected: true,
		},
		{
			name:     "C arm missing prior validation",
			events:   []BTCAblationEvent{evt("C", "BTC", BTCAblationDirectionNegative, BTCAblationPhaseReinforcement, 1), evt("C", "BTC", BTCAblationDirectionNegative, BTCAblationPhaseReinforcement, 2)},
			expected: false,
		},
		{
			name:     "C arm with prior validation",
			events:   []BTCAblationEvent{evt("C", "BTC", BTCAblationDirectionNegative, BTCAblationPhaseValidation, 1), evt("C", "BTC", BTCAblationDirectionNegative, BTCAblationPhaseReinforcement, 2), evt("C", "BTC", BTCAblationDirectionNegative, BTCAblationPhaseReinforcement, 3)},
			expected: true,
		},
		{
			name:     "Direction flip",
			events:   []BTCAblationEvent{evt("B", "BTC", BTCAblationDirectionPositive, BTCAblationPhaseReinforcement, 1), evt("B", "BTC", BTCAblationDirectionNegative, BTCAblationPhaseReinforcement, 2)},
			expected: false,
		},
		{
			name:     "Gap between events",
			events:   []BTCAblationEvent{evt("B", "BTC", BTCAblationDirectionPositive, BTCAblationPhaseReinforcement, 1), evt("B", "BTC", BTCAblationDirectionPositive, BTCAblationPhaseReinforcement, 4)},
			expected: false,
		},
		{
			name:     "Repeated reinforcement same direction",
			events:   []BTCAblationEvent{evt("B", "BTC", BTCAblationDirectionPositive, BTCAblationPhaseReinforcement, 1), evt("B", "BTC", BTCAblationDirectionPositive, BTCAblationPhaseReinforcement, 1)},
			expected: true,
		},
		{
			name:     "Both signs present, but pair matches",
			events:   []BTCAblationEvent{evt("B", "BTC", BTCAblationDirectionPositive, BTCAblationPhaseReinforcement, 1), evt("B", "BTC", BTCAblationDirectionPositive, BTCAblationPhaseReinforcement, 2), evt("B", "BTC", BTCAblationDirectionNegative, BTCAblationPhaseReinforcement, 3), evt("B", "BTC", BTCAblationDirectionNegative, BTCAblationPhaseReinforcement, 4)},
			expected: true,
		},
		{
			name:     "ETH rejected",
			events:   []BTCAblationEvent{evt("B", "ETH", BTCAblationDirectionPositive, BTCAblationPhaseReinforcement, 1), evt("B", "ETH", BTCAblationDirectionPositive, BTCAblationPhaseReinforcement, 2)},
			expected: false,
		},
		{
			name:     "Missing prior arm for C",
			events:   []BTCAblationEvent{evt("C", "BTC", BTCAblationDirectionPositive, BTCAblationPhaseReinforcement, 1), evt("C", "BTC", BTCAblationDirectionPositive, BTCAblationPhaseReinforcement, 2), evt("C", "BTC", BTCAblationDirectionPositive, BTCAblationPhaseReinforcement, 3)},
			expected: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := BTCAblationEligibility(tt.events)
			if got != tt.expected {
				t.Fatalf("expected %v, got %v", tt.expected, got)
			}
		})
	}
}
