package strategy

import "testing"

func TestDetermineMarketState(t *testing.T) {
	tests := []struct {
		name     string
		score    float64
		expected MarketState
	}{
		{"high_trend", 0.85, StateTrend},
		{"medium_meandreverse", 0.65, StateMeanReversion},
		{"low_highvol", 0.45, StateHighVolatility},
		{"micro", 0.1, StateLowVolatility},
		{"nil_context", -1.0, StateLowVolatility},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var ctx *GameMasterContext
			if tt.name != "nil_context" {
				var err error
				ctx, err = NewGameMasterContext("BTCUSD", "decision1", 0, 0, "", tt.score, []string{}, "", 0, "", []string{}, []string{}, "", false, false)
				if err != nil {
					t.Fatalf("unexpected error creating context: %v", err)
				}
			}
			got := DetermineMarketState(ctx)
			if got != tt.expected {
				t.Fatalf("expected %s, got %s", tt.expected, got)
			}
		})
	}
}
