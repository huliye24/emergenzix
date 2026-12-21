package historical

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
)

// Fixture represents a synthetic matchup scenario between a candidate or control and its rivals in a specific world.
// It contains deterministic fields based on the input identifiers.
// The configuration is deliberately minimal; the goal is to generate a stable 72‑fixture table
// for unit tests without external dependencies.
//
// Generation rules:
//   • There must be at least two candidates and at least two controls – otherwise generation is rejected.
//   • Candidate and control slices are deduplicated; duplicate entries result in an error.
//   • Inputs are sorted to ensure a deterministic order.
//   • For each world we emit one fixture per candidate and per control.
//   • A candidate fixture lists all other candidates as rivals, while a control fixture lists
//     all other controls as rivals.
//   • The world seed is `world_index * 1000` which is deterministic.
//   • RiskID and CostID are derived from the world id.

// Fixture is the data structure returned by GenerateFixtures.
// The fields are intentionally simple for unit testing and deterministic generation.
//
// Development note: Use a capital of 100,000 for all fixtures; this is an arbitrary
// stable value chosen for deterministic unit tests.

type Fixture struct {
	WorldID       string
	OwnID         string
	RivalIDs      []string
	Capital       float64
	RivalSnapshot string
	ExogenousSeed int64
	RiskID        string
	CostID        string
}

// GenerateFixtures builds a deterministic set of fixtures for the provided candidates, controls and worlds.
// It returns an error when the input size constraints are violated or duplicates exist.
func GenerateFixtures(candidates []string, controls []string, worlds []string) ([]Fixture, error) {
	// Basic validation
	if len(candidates) < 2 {
		return nil, errors.New("at least two candidates required")
	}
	if len(controls) < 2 {
		return nil, errors.New("at least two controls required")
	}

	// Detect duplicates
	seen := make(map[string]struct{})
	for _, id := range candidates {
		if _, ok := seen[id]; ok {
			return nil, fmt.Errorf("duplicate candidate id: %s", id)
		}
		seen[id] = struct{}{}
	}
	seen = make(map[string]struct{})
	for _, id := range controls {
		if _, ok := seen[id]; ok {
			return nil, fmt.Errorf("duplicate control id: %s", id)
		}
		seen[id] = struct{}{}
	}

	// Sort to guarantee determinism
	sort.Strings(candidates)
	sort.Strings(controls)
	sort.Strings(worlds)

	const capital = 100000.0
	fixtures := make([]Fixture, 0, len(worlds)*(len(candidates)+len(controls)))

	for wIdx, wID := range worlds {
		seed := int64(wIdx * 1000)
		riskID := fmt.Sprintf("risk%s", wID)
		costID := fmt.Sprintf("cost%s", wID)

		// Candidate fixtures
		for _, cand := range candidates {
			rivals := make([]string, 0, len(candidates)-1)
			for _, other := range candidates {
				if other != cand {
					rivals = append(rivals, other)
				}
			}
			sort.Strings(rivals)
			snapshotBytes, _ := json.Marshal(rivals)
			snapshot := string(snapshotBytes)
			fixtures = append(fixtures, Fixture{
				WorldID:       wID,
				OwnID:         cand,
				RivalIDs:      rivals,
				Capital:       capital,
				RivalSnapshot: snapshot,
				ExogenousSeed: seed,
				RiskID:        riskID,
				CostID:        costID,
			})
		}
		// Control fixtures
		for _, ctrl := range controls {
			rivals := make([]string, 0, len(controls)-1)
			for _, other := range controls {
				if other != ctrl {
					rivals = append(rivals, other)
				}
			}
			sort.Strings(rivals)
			snapshotBytes, _ := json.Marshal(rivals)
			snapshot := string(snapshotBytes)
			fixtures = append(fixtures, Fixture{
				WorldID:       wID,
				OwnID:         ctrl,
				RivalIDs:      rivals,
				Capital:       capital,
				RivalSnapshot: snapshot,
				ExogenousSeed: seed,
				RiskID:        riskID,
				CostID:        costID,
			})
		}
	}

	return fixtures, nil
}
