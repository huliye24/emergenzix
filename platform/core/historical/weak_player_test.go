package historical

import "testing"

func TestUpdatePlayerRetention(t *testing.T) {
	players := []*Player{
		{ID: "A", Balance: 100},
		{ID: "B", Balance: 50},
		{ID: "C", Balance: 20},
		{ID: "D", Balance: 10},
		{ID: "E", Balance: 5},
	}

	// Simulate 12 rounds where E is always bottom
	for round := 0; round < 12; round++ {
		ranked := []string{"A", "B", "C", "D", "E"}
		UpdatePlayerRetention(players, ranked)
	}

	// After 10 rounds bottom, E should be retained
	for _, p := range players {
		if p.ID == "E" {
			if !p.Retained {
				t.Errorf("E should be retained after 10 rounds at bottom")
			}
			if p.BottomCount != 12 {
				t.Errorf("E bottom count expected 12, got %d", p.BottomCount)
			}
		} else {
			if p.Retained {
				t.Errorf("%s should not be retained", p.ID)
			}
		}
	}
}

func TestRetentionWithZeroBalance(t *testing.T) {
	players := []*Player{
		{ID: "X", Balance: 0},
	}
	// 10 rounds bottom
	for i := 0; i < 10; i++ {
		UpdatePlayerRetention(players, []string{"X"})
	}
	if players[0].Retained {
		t.Errorf("Player with zero balance should not be retained")
	}
}

func TestRetentionDoesNotAutoRegroupProfit(t *testing.T) {
	players := []*Player{
		{ID: "Y", Balance: 100},
		{ID: "Z", Balance: 10},
	}
	// Y is the profitable top each round; Z is the bottom. Only Z may be
	// considered for retention, and Y must not be auto-regrouped.
	for i := 0; i < 15; i++ {
		UpdatePlayerRetention(players, []string{"Y", "Z"})
	}
	if players[0].Retained {
		t.Errorf("Profitable top player should not be auto retained")
	}
	if !players[1].Retained {
		t.Errorf("Bottom weak player should be retained")
	}
}
