package strategy

import (
	"errors"
	"sort"
)

// Factor represents a single factor in the KIL pool.
// ID is expected to be unique.
// Weight is a numeric value associated with the factor.
//
// The implementation deliberately keeps the struct small and serializable.
// It mirrors the limited interface required by the incremental equivalence tests.
//
// In a full system this might contain additional metadata, reference to the
// associated dataset version, scaler, and other auxiliary fields.
// For the purposes of the test we only need ID and Weight.
type KILAP06Factor struct {
	ID     string
	Weight float64
}

// Metrics holds simple aggregate metrics used by the tests.
// TotalWeight is the sum of all factor weights.
// Loss is the sum of squared weights –
// a stand‑in for a more complex loss function.
// R, C values are omitted as they are not needed for the equivalence checks.
//
// All values are computed deterministically from the current pool contents.
//
// The struct is exported so it can be used directly in tests.
type KILAP06Metrics struct {
	TotalWeight float64
	Loss        float64
}

// KILPool represents a fixed‑capacity pool of factors.
// The pool stores factors in a map for fast lookup and keeps an ordered slice
// of IDs for deterministic ordering used in the tests.
//
// Only the incremental add/remove operations are implemented.  The pool is
// never expanded beyond a small static size in the tests.
type KILAP06KILPool struct {
	factors map[string]float64
	order   []string // sorted list of factor IDs
	metrics KILAP06Metrics
}

// NewKILPool returns a freshly initialized pool.
func KILAP06NewKILPool() *KILAP06KILPool {
	return &KILAP06KILPool{
		factors: make(map[string]float64),
		order:   []string{},
	}
}

// Add inserts a factor into the pool.  The operation accepts the new factor
// if it is the first one or its weight does not exceed the current loss plus
// one.  Duplicate IDs are rejected with an error.
func (p *KILAP06KILPool) Add(f KILAP06Factor) error {
	if _, exists := p.factors[f.ID]; exists {
		return errors.New("factor already exists")
	}
	// Accept first factor unconditionally.
	if len(p.factors) == 0 {
		p.factors[f.ID] = f.Weight
		p.metrics = KILAP06computeMetrics(p.factors)
		p.order = KILAP06updateOrder(p.order, f.ID)
		return nil
	}
	// Accept if weight <= current loss + 1.
	if f.Weight <= p.metrics.Loss+1 {
		p.factors[f.ID] = f.Weight
		p.metrics = KILAP06computeMetrics(p.factors)
		p.order = KILAP06updateOrder(p.order, f.ID)
		return nil
	}
	// Reject the addition – state unchanged.
	return nil
}

// Remove deletes a factor from the pool.  The operation accepts the removal
// if the loss after removing does not increase compared to the current loss.
// An error is returned for unknown IDs.
func (p *KILAP06KILPool) Remove(id string) error {
	if _, exists := p.factors[id]; !exists {
		return errors.New("factor not found")
	}
	// create a copy without the factor
	newMap := make(map[string]float64, len(p.factors)-1)
	for k, v := range p.factors {
		if k != id {
			newMap[k] = v
		}
	}
	newMetrics := KILAP06computeMetrics(newMap)
	if newMetrics.Loss <= p.metrics.Loss {
		p.factors = newMap
		p.metrics = newMetrics
		p.order = KILAP06removeFromOrder(p.order, id)
		return nil
	}
	return nil
}

// computeMetrics calculates metrics from a map of factor ID to weight.
func KILAP06computeMetrics(m map[string]float64) KILAP06Metrics {
	var total, loss float64
	for _, w := range m {
		total += w
		loss += w * w
	}
	return KILAP06Metrics{TotalWeight: total, Loss: loss}
}

// updateOrder returns a new slice sorted by ID including the supplied id.
func KILAP06updateOrder(prev []string, newID string) []string {
	// Append and sort.  The slice is small in the tests so simple O(n log n) is fine.
	combined := append([]string{}, prev...)
	combined = append(combined, newID)
	sort.Strings(combined)
	return combined
}

// removeFromOrder returns a new slice without the supplied ID.
func KILAP06removeFromOrder(prev []string, id string) []string {
	out := make([]string, 0, len(prev)-1)
	for _, v := range prev {
		if v != id {
			out = append(out, v)
		}
	}
	sort.Strings(out)
	return out
}

// RecomputeFromScratch creates a new pool from the provided slice of factors
// and returns the resulting metrics.  This helper is used by the tests to
// validate that incremental operations preserve equivalence.
func KILAP06RecomputeFromScratch(factors []KILAP06Factor) KILAP06Metrics {
	m := make(map[string]float64, len(factors))
	for _, f := range factors {
		m[f.ID] = f.Weight
	}
	return KILAP06computeMetrics(m)
}

// CurrentMetrics returns the current metrics of the pool.
func (p *KILAP06KILPool) CurrentMetrics() KILAP06Metrics {
	return p.metrics
}

// CurrentFactors returns a deterministic slice of factors in ID order.
func (p *KILAP06KILPool) CurrentFactors() []KILAP06Factor {
	factors := make([]KILAP06Factor, 0, len(p.factors))
	for _, id := range p.order {
		factors = append(factors, KILAP06Factor{ID: id, Weight: p.factors[id]})
	}
	return factors
}

// Clone creates a deep copy of the pool suitable for independent manipulations.
// It is not used directly in the tests but can aid future extensions.
func (p *KILAP06KILPool) Clone() *KILAP06KILPool {
	cp := KILAP06NewKILPool()
	for k, v := range p.factors {
		cp.factors[k] = v
	}
	cp.order = append([]string{}, p.order...)
	cp.metrics = p.metrics
	return cp
}

// version is kept for future compatibility with the full system.
var KILAP06version = "v0"

// This file intentionally contains minimal logic to satisfy the incremental
// equivalence tests while remaining simple, type‑safe, and free of external
// dependencies.
