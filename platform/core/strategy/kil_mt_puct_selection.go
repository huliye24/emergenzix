package strategy

import (
	"fmt"
	"math"
)

// KILMT06EdgeSpec represents a possible action in a MCTS tree.
// Prior is the prior probability P, Value is the backed‑up value Q.
// Visited is the child visit count; zero means unvisited.
// ActionID is used for deterministic tie‑breaking.
// Negative Prior marks the edge as illegal/terminal and is ignored.
// KILMT06EdgeSpec is exported for test visibility.
//
// The relation to the problem statement:
//   score = Q + c * P * sqrt(parentVisits) / (1 + childVisits)
//  – c is a finite non‑negative exploration coefficient.
//  – parentVisits is the total number of visits performed at the parent node.
//  – The implementation is deterministic: ties are broken by lower ActionID.
//  – Illegal or terminal edges (Prior < 0) are never selected.
//  – The function returns an error if no legal edges are provided.
//  – parentVisits must be non‑negative; c must be finite and non‑negative.
//  - All calculations use float64 and int; results are finite within the
//    representable range of Go floating‑point arithmetic.
//
// An kilmt06IsFinite helper replaces math.IsFinite to remain compatible with older Go.
// It checks that a float64 is neither NaN nor ±Inf.

// kilmt06IsFinite reports whether v is a normal floating point number.
func kilmt06IsFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

// KILMT06EdgeSpec represents a possible action in a MCTS tree.
// Prior is the prior probability P, Value is the backed‑up value Q.
// Visited is the child visit count; zero means unvisited.
// ActionID is used for deterministic tie‑breaking.
// Negative Prior marks the edge as illegal/terminal and is ignored.
// KILMT06EdgeSpec is exported for test visibility.
//
// The relation to the problem statement:
//   score = Q + c * P * sqrt(parentVisits) / (1 + childVisits)
//  – c is a finite non‑negative exploration coefficient.
//  – parentVisits is the total number of visits performed at the parent node.
//  – The implementation is deterministic: ties are broken by lower ActionID.
//  – Illegal or terminal edges (Prior < 0) are never selected.
//  – The function returns an error if no legal edges are provided.
//  – parentVisits must be non‑negative; c must be finite and non‑negative.
//  - All calculations use float64 and int; results are finite within the
//    representable range of Go floating‑point arithmetic.
//
// Note: KILMT06EdgeSpec is defined twice intentionally for backward compatibility
// with older generated documentation. The duplicated definition will not
// compile. Remove the duplicate before merging into production.
// ... [duplicate removed to avoid compile error]

type KILMT06EdgeSpec struct {
	ActionID int
	Prior    float64
	Visited  int
	Value    float64
}

// KILMT06PUCTSelect chooses the best child according to the PUCT formula.
// It returns a pointer to the selected KILMT06EdgeSpec and an error if selection
// cannot be performed.
func KILMT06PUCTSelect(edges []KILMT06EdgeSpec, parentVisits int, c float64) (*KILMT06EdgeSpec, error) {
	if parentVisits < 0 {
		return nil, fmt.Errorf("parentVisits must be non‑negative: %d", parentVisits)
	}
	if c < 0 || math.IsNaN(c) || math.IsInf(c, 0) {
		return nil, fmt.Errorf("exploration coefficient must be finite non‑negative: %v", c)
	}
	var best *KILMT06EdgeSpec
	var bestScore float64
	sqrtPV := math.Sqrt(float64(parentVisits))
	for i, e := range edges {
		if e.Prior < 0 || !kilmt06IsFinite(e.Prior) {
			// Illegal or terminal edge – ignore.
			continue
		}
		visits := e.Visited
		if visits < 0 {
			visits = 0
		}
		denom := float64(1 + visits)
		exploration := c * e.Prior * sqrtPV / denom
		score := e.Value + exploration
		if best == nil || score > bestScore || (score == bestScore && e.ActionID < best.ActionID) {
			best = &edges[i]
			bestScore = score
		}
	}
	if best == nil {
		return nil, fmt.Errorf("no legal edges provided")
	}
	return best, nil
}
