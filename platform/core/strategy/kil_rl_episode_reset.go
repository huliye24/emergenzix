package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"sync"
)

// Episode represents a deterministic episode reset state.
// The ID is a hash of the run seed combined with the episode ordinal.
// The BeginState contains minimal immutable information for the episode.
// Current implementation only tracks the intrinsic budget.

type KILRL10Episode struct {
	ID         string
	Ordinal    int
	Seed       int64
	BeginState map[string]any
}

// episodeDeadline defines a global cap on total episodes.
// For the purposes of this implementation, set to an arbitrary large number.
const KILRL10episodeDeadline = 1 << 30

var (
	KILRL10mu           sync.Mutex
	KILRL10usedOrdinals = make(map[int]bool)
)

// ResetEpisode creates a new Episode given a run seed, generation, and ordinal.
// It returns an error if the ordinal has already been used or exceeds the global deadline.
func KILRL10ResetEpisode(runSeed int64, generation int, ordinal int) (*KILRL10Episode, error) {
	if ordinal < 0 {
		return nil, errors.New("ordinal must be non-negative")
	}
	KILRL10mu.Lock()
	defer KILRL10mu.Unlock()
	if KILRL10usedOrdinals[ordinal] {
		return nil, fmt.Errorf("ordinal %d already used", ordinal)
	}
	if ordinal > KILRL10episodeDeadline {
		return nil, fmt.Errorf("ordinal %d exceeds global episode limit %d", ordinal, KILRL10episodeDeadline)
	}
	seed := runSeed
	// combine runSeed, generation and ordinal into hash for deterministic ID.
	h := sha256.Sum256([]byte(fmt.Sprintf("%d:%d:%d", seed, generation, ordinal)))
	id := hex.EncodeToString(h[:])
	e := &KILRL10Episode{ID: id, Ordinal: ordinal, Seed: seed, BeginState: map[string]any{"budget": 100000}}
	KILRL10usedOrdinals[ordinal] = true
	return e, nil
}

// ResetEpisodeByOrdinalOnly uses runSeed and ordinal only for deterministic reset.
// This helper is useful when generation is implicit.
func KILRL10ResetEpisodeByOrdinalOnly(runSeed int64, ordinal int) (*KILRL10Episode, error) {
	return KILRL10ResetEpisode(runSeed, 0, ordinal)
}
