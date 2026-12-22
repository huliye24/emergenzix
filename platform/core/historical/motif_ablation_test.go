package historical

import (
	"testing"
	"time"
)

// helpers to create events
func motifEvt(arm, symbol string, dir MotifAblationDirection, phase MotifAblationPhase, ts time.Duration) MotifAblationEvent {
	return MotifAblationEvent{Arm: arm, Symbol: symbol, Dir: dir, Phase: phase, Moment: time.Unix(int64(ts)*4*60*60, 0)}
}

func TestMotifAblationEligibility(t *testing.T) {
	tests := []struct {
		name     string
		events   []MotifAblationEvent
		expected bool
	}{
		{
			name:     "B arm valid reinforcement pair",
			events:   []MotifAblationEvent{motifEvt("B", "BTC", MotifAblationDirectionPositive, MotifAblationPhaseReinforcement, 1), motifEvt("B", "BTC", MotifAblationDirectionPositive, MotifAblationPhaseReinforcement, 2)},
			expected: true,
		},
		{
			name:     "C arm missing prior validation",
			events:   []MotifAblationEvent{motifEvt("C", "BTC", MotifAblationDirectionNegative, MotifAblationPhaseReinforcement, 1), motifEvt("C", "BTC", MotifAblationDirectionNegative, MotifAblationPhaseReinforcement, 2)},
			expected: false,
		},
		{
			name:     "C arm with prior validation",
			events:   []MotifAblationEvent{motifEvt("C", "BTC", MotifAblationDirectionNegative, MotifAblationPhaseValidation, 1), motifEvt("C", "BTC", MotifAblationDirectionNegative, MotifAblationPhaseReinforcement, 2), motifEvt("C", "BTC", MotifAblationDirectionNegative, MotifAblationPhaseReinforcement, 3)},
			expected: true,
		},
		{
			name:     "Direction flip",
			events:   []MotifAblationEvent{motifEvt("B", "BTC", MotifAblationDirectionPositive, MotifAblationPhaseReinforcement, 1), motifEvt("B", "BTC", MotifAblationDirectionNegative, MotifAblationPhaseReinforcement, 2)},
			expected: false,
		},
		{
			name:     "Gap between events",
			events:   []MotifAblationEvent{motifEvt("B", "BTC", MotifAblationDirectionPositive, MotifAblationPhaseReinforcement, 1), motifEvt("B", "BTC", MotifAblationDirectionPositive, MotifAblationPhaseReinforcement, 4)},
			expected: false,
		},
		{
			name:     "Repeated reinforcement same direction",
			events:   []MotifAblationEvent{motifEvt("B", "BTC", MotifAblationDirectionPositive, MotifAblationPhaseReinforcement, 1), motifEvt("B", "BTC", MotifAblationDirectionPositive, MotifAblationPhaseReinforcement, 1)},
			expected: true,
		},
		{
			name:     "Both signs present, but pair matches",
			events:   []MotifAblationEvent{motifEvt("B", "BTC", MotifAblationDirectionPositive, MotifAblationPhaseReinforcement, 1), motifEvt("B", "BTC", MotifAblationDirectionPositive, MotifAblationPhaseReinforcement, 2), motifEvt("B", "BTC", MotifAblationDirectionNegative, MotifAblationPhaseReinforcement, 3), motifEvt("B", "BTC", MotifAblationDirectionNegative, MotifAblationPhaseReinforcement, 4)},
			expected: true,
		},
		{
			name:     "ETH rejected",
			events:   []MotifAblationEvent{motifEvt("B", "ETH", MotifAblationDirectionPositive, MotifAblationPhaseReinforcement, 1), motifEvt("B", "ETH", MotifAblationDirectionPositive, MotifAblationPhaseReinforcement, 2)},
			expected: false,
		},
		{
			name:     "Missing prior arm for C",
			events:   []MotifAblationEvent{motifEvt("C", "BTC", MotifAblationDirectionPositive, MotifAblationPhaseReinforcement, 1), motifEvt("C", "BTC", MotifAblationDirectionPositive, MotifAblationPhaseReinforcement, 2), motifEvt("C", "BTC", MotifAblationDirectionPositive, MotifAblationPhaseReinforcement, 3)},
			expected: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := MotifAblationEligibility(tt.events)
			if got != tt.expected {
				t.Fatalf("expected %v, got %v", tt.expected, got)
			}
		})
	}
}
