package historical

import "fmt"

const minBlockCount = 1

// supportGroup stores per‑group support values.
type supportGroup struct {
	histBlocks int
	histOpts   int
	gameBlocks int
}

// KSLSupportMap tracks game and historical support per frozen group.
// It allows computing how many historical opportunities are shared with the game.
// The mapping is intentionally simple and purely computational – no external
// dependencies are required.
//
// The struct includes helper methods to report overall coverage statistics.
//
// Public API remains unchanged.

type KSLSupportMap struct {
	groups map[string]supportGroup
}

// NewKSLSupportMap constructs an empty map.
func NewKSLSupportMap() *KSLSupportMap {
	return &KSLSupportMap{groups: make(map[string]supportGroup)}
}

// AddGroup adds or overwrites support data for a single group.
func (m *KSLSupportMap) AddGroup(group string, game int, hist int, opts int) {
	if group == "" {
		panic("group name cannot be empty")
	}
	if game < 0 || hist < 0 || opts < 0 {
		panic("support counts cannot be negative")
	}
	m.groups[group] = supportGroup{gameBlocks: game, histBlocks: hist, histOpts: opts}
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
	for _, s := range m.groups {
		// number of shared blocks in this group
		sharedBlocks := min(s.gameBlocks, s.histBlocks, minBlockCount)
		if s.histOpts == 0 {
			bd.Unknown++
		} else if s.gameBlocks == 0 && s.histBlocks > 0 {
			bd.OnlyHist++
		} else if s.histBlocks == 0 && s.gameBlocks > 0 {
			bd.OnlyGame++
		} else if sharedBlocks > 0 {
			bd.Shared++
		} else {
			bd.Sparse++
		}
		bd.NumHistOps += s.histOpts
	}
	if len(m.groups) > 0 {
		bd.CoveragePct = float64(bd.Shared) / float64(len(m.groups)) * 100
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
