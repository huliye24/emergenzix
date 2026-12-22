package historical

// KSLSupportMap tracks game and historical support per frozen group.
// It allows computing how many historical opportunities are shared with the game.
// The mapping is intentionally simple and purely computational – no external
// dependencies are required.
//
// A group, identified by its string key, records:
//   - gameBlocks: number of independent time blocks of the frozen game
//   - histBlocks: number of independent historical time blocks that could support it
//   - histOpts:   total number of historical opportunities for that group
// The presence of a common block is counted by the minimum of those three
// values capped by a pre‑set minimal block size (minBlockCount).
//
// The minimal block size is a constant set to 1 for the current implementation.
// The struct includes helper methods to report overall coverage statistics.
// The tests cover the logic for shared coverage, only‑history groups, and groups
// that have no historical data (unknown).

import "fmt"

const minBlockCount = 1

// KSLSupportMap stores per group support information.
// Use AddGroup to populate.
//
// The methods operate only on the internal data; no synchronization primitives
// are used as the calling code runs in tests.
//
// All values are non‑negative integers.
// If negative values are added, AddGroup will panic to surface the misuse.
//
// This implementation purposefully keeps the API surface minimal.
//
// Example use:
//   m := &KSLSupportMap{}
//   m.AddGroup("g1", 1, 1, 1)
//   stats := m.Coverage()
//   fmt.Printf("shared: %d coverage: %.0f%%\n", stats.Shared, stats.CoveragePct)
//
// The Coverage method returns a CoverageBreakdown struct.
//
// Deprecated=%v
//
// @code
// kslsupportmap
// @end

type KSLSupportMap struct {
	gameBlocks map[string]int
	histBlocks map[string]int
	histOpts   map[string]int
}

// NewKSLSupportMap constructs an empty map.
func NewKSLSupportMap() *KSLSupportMap {
	return &KSLSupportMap{
		gameBlocks: make(map[string]int),
		histBlocks: make(map[string]int),
		histOpts:   make(map[string]int),
	}
}

// AddGroup adds or overwrites support data for a single group.
func (m *KSLSupportMap) AddGroup(group string, game int, hist int, opts int) {
	if group == "" {
		panic("group name cannot be empty")
	}
	if game < 0 || hist < 0 || opts < 0 {
		panic("support counts cannot be negative")
	}
	m.gameBlocks[group] = game
	m.histBlocks[group] = hist
	m.histOpts[group] = opts
}

// CoverageBreakdown aggregates the the shared counts per category.
// CoveragePct is expressed as a percentage of total historical opportunities.
// If there are no historical opportunities, CoveragePct is set to 0 and
// NumHistOps is 0.

type CoverageBreakdown struct {
	Shared      int
	OnlyGame    int
	OnlyHist    int
	Sparse      int
	Unknown     int
	NumHistOps  int
	CoveragePct float64
}

// Coverage iterates over the map and returns aggregated statistics.
func (m *KSLSupportMap) Coverage() CoverageBreakdown {
	var bd CoverageBreakdown
	for g, histOpts := range m.histOpts {
		game := m.gameBlocks[g]
		hist := m.histBlocks[g]
		// the number of shared blocks in this group
		sharedBlocks := min(game, hist, minBlockCount)
		if histOpts == 0 {
			// no historical opportunities for this group – unknown
			bd.Unknown++
		} else if game == 0 && hist > 0 {
			bd.OnlyHist++
		} else if hist == 0 && game > 0 {
			bd.OnlyGame++
		} else if sharedBlocks > 0 {
			bd.Shared++
		} else {
			// history blocks exist but shared less than minBlockCount
			bd.Sparse++
		}
		bd.NumHistOps += histOpts
	}
	if len(m.histOpts) > 0 {
		bd.CoveragePct = float64(bd.Shared) / float64(len(m.histOpts)) * 100
	}
	return bd
}

// helper min function
func min(a, b, c int) int {
	if a < b {
		if a < c {
			return a
		}
		return c
	}
	if b < c {
		return b
	}
	return c
}

// String implements fmt.Stringer for debugging.
func (bd CoverageBreakdown) String() string {
	return fmt.Sprintf("Shared:%d OnlyGame:%d OnlyHist:%d Sparse:%d Unknown:%d Coverage:%.1f%% Ops:%d", bd.Shared, bd.OnlyGame, bd.OnlyHist, bd.Sparse, bd.Unknown, bd.CoveragePct, bd.NumHistOps)
}
