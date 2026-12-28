package strategy

import (
	"errors"
	"fmt"
	"sort"
	"sync"
)

// Descriptor defines the behavioral descriptor for a strategy candidate.
// The fields must be exactly those used by the tests.
type KILNE06Descriptor struct {
	Horizon  int
	Turnover int
	Regime   string
}

// Candidate represents an entry to be added to the MAP‑Elites archive.
type KILNE06Candidate struct {
	ID                string
	KILNE06Descriptor KILNE06Descriptor
	Quality           float64
}

// resultStatus indicates the result of an Add operation.
type KILNE06resultStatus string

const (
	KILNE06StatusAdded    KILNE06resultStatus = "added"
	KILNE06StatusReplaced KILNE06resultStatus = "replaced"
	KILNE06StatusRejected KILNE06resultStatus = "rejected"
	KILNE06StatusUnknown  KILNE06resultStatus = "unknown"
)

// Result is returned by Add.
type KILNE06Result struct {
	Status KILNE06resultStatus
	Prev   *KILNE06Candidate
}

// MapElites is a deterministic, bounded MAP‑Elites archive.
// It stores at most one elite per allowed descriptor cell.
// All methods are safe for concurrent use.
type KILNE06MapElites struct {
	mu sync.RWMutex
	// cells maps descriptor keys to the elite candidate.
	cells map[string]*KILNE06Candidate

	horizonSet  map[int]bool
	turnoverSet map[int]bool
	regimeSet   map[string]bool
	comparer    func(a, b float64) int
}

// NewMapElites constructs a new archive with fixed descriptor bins.
func KILNE06NewMapElites(horizons []int, turnovers []int, regimes []string, comparer func(a, b float64) int) *KILNE06MapElites {
	hs := make(map[int]bool, len(horizons))
	for _, v := range horizons {
		hs[v] = true
	}
	ts := make(map[int]bool, len(turnovers))
	for _, v := range turnovers {
		ts[v] = true
	}
	rs := make(map[string]bool, len(regimes))
	for _, v := range regimes {
		rs[v] = true
	}
	return &KILNE06MapElites{
		cells:       make(map[string]*KILNE06Candidate),
		horizonSet:  hs,
		turnoverSet: ts,
		regimeSet:   rs,
		comparer:    comparer,
	}
}

// keyFromDescriptor returns a deterministic key for a descriptor or false if any value is out of range.
func (m *KILNE06MapElites) keyFromDescriptor(d KILNE06Descriptor) (string, bool) {
	if !m.horizonSet[d.Horizon] || !m.turnoverSet[d.Turnover] || !m.regimeSet[d.Regime] {
		return "", false
	}
	return fmt.Sprintf("%d:%d:%s", d.Horizon, d.Turnover, d.Regime), true
}

// Add inserts a candidate into the archive following MAP‑Elites rules.
func (m *KILNE06MapElites) Add(c KILNE06Candidate) (KILNE06Result, error) {
	key, ok := m.keyFromDescriptor(c.KILNE06Descriptor)
	if !ok {
		return KILNE06Result{Status: KILNE06StatusUnknown}, fmt.Errorf("descriptor unknown: %+v", c.KILNE06Descriptor)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	existing, exists := m.cells[key]
	if !exists {
		m.cells[key] = &c
		return KILNE06Result{Status: KILNE06StatusAdded}, nil
	}
	// Compare quality; smaller value is better for this example.
	cmp := m.comparer(c.Quality, existing.Quality)
	if cmp < 0 {
		m.cells[key] = &c
		return KILNE06Result{Status: KILNE06StatusReplaced, Prev: existing}, nil
	}
	if cmp == 0 {
		// Tie‑breaker: lexicographically larger ID wins.
		if c.ID > existing.ID {
			m.cells[key] = &c
			return KILNE06Result{Status: KILNE06StatusReplaced, Prev: existing}, nil
		}
		return KILNE06Result{Status: KILNE06StatusRejected, Prev: existing}, nil
	}
	return KILNE06Result{Status: KILNE06StatusRejected, Prev: existing}, nil
}

// Snapshot returns a deterministic slice of all elite candidates, sorted by key.
func (m *KILNE06MapElites) Snapshot() []KILNE06Candidate {
	m.mu.RLock()
	defer m.mu.RUnlock()
	keys := make([]string, 0, len(m.cells))
	for k := range m.cells {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make([]KILNE06Candidate, 0, len(keys))
	for _, k := range keys {
		if c, ok := m.cells[k]; ok {
			out = append(out, *c)
		}
	}
	return out
}

// Len returns the number of occupied cells.
func (m *KILNE06MapElites) Len() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.cells)
}

// Get retrieves the candidate for a descriptor if present.
func (m *KILNE06MapElites) Get(d KILNE06Descriptor) (*KILNE06Candidate, bool) {
	key, ok := m.keyFromDescriptor(d)
	if !ok {
		return nil, false
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	c, exists := m.cells[key]
	if !exists {
		return nil, false
	}
	return c, true
}

// ErrUnknownDescriptor is returned if the descriptor is not part of the archive configuration.
var KILNE06ErrUnknownDescriptor = errors.New("unknown descriptor")
