package historical

import "sort"

// Player represents a participant in the historical simulation.
// The implementation focuses only on the fields needed for weak
// player retention logic.
// +k8s:deepcopy-gen=false
type Player struct {
	ID          string
	Balance     float64
	Retained    bool // true if player meets the 10‑round bottom criteria
	BottomCount int  // consecutive rounds at the bottom rank
	Exited      bool // whether exit condition triggered
}

// UpdatePlayerRetention updates the Retained flag of players based
// on their ranking order. rankedIDs is a slice of player IDs in
// ascending ranking order (index 0 = best). After 10 consecutive
// bottom ranks, a player with a positive balance and not exited is
// marked as retained.
func UpdatePlayerRetention(players []*Player, rankedIDs []string) {
	// Build map id->player for fast lookup.
	byID := make(map[string]*Player, len(players))
	for _, p := range players {
		byID[p.ID] = p
	}
	// reset all BottomCount to 0 if not bottom.
	// For sorted ranks, bottom is last element.
	bottomID := ""
	if len(rankedIDs) > 0 {
		bottomID = rankedIDs[len(rankedIDs)-1]
	}
	for _, p := range players {
		if p.ID == bottomID {
			p.BottomCount++
		} else {
			p.BottomCount = 0
		}
		if p.BottomCount >= 10 && p.Balance > 0 && !p.Exited {
			p.Retained = true
		} else {
			p.Retained = false
		}
	}
}

// RetainedPlayers returns a slice of players that are currently retained.
func RetainedPlayers(players []*Player) []*Player {
	ret := make([]*Player, 0)
	for _, p := range players {
		if p.Retained {
			ret = append(ret, p)
		}
	}
	return ret
}

// BottomPlayerIDs returns the IDs of players who are at bottom rank for
// the provided ranking slice. Useful for testing.
func BottomPlayerIDs(rankedIDs []string) []string {
	if len(rankedIDs) == 0 {
		return nil
	}
	return []string{rankedIDs[len(rankedIDs)-1]}
}

// For tests, we expose a helper to sort players by ID to make
// deterministic lookups.
func SortPlayersByID(players []*Player) {
	sort.Slice(players, func(i, j int) bool {
		return players[i].ID < players[j].ID
	})
}
