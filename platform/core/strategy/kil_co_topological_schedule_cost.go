package strategy

// KILCO08 provides utilities to compare deterministic topological evaluation orders.
// It computes operation counts, estimated peak live bytes, and planned buffer pressure
// for a given execution order without actually executing the strategy nodes.

import (
	"errors"
	"fmt"
)

// KILCO08Node represents a primitive operation in the strategy IR.
// Only the fields required for scheduling cost analysis are defined.
// ID must be unique within a graph.
// OpCost and MemBytes are caller provided cost estimates.
// Inputs are IDs of prerequisite nodes.
// Identical purely structural nodes should have identical ID, OpCost, MemBytes and Inputs.
// For simplicity, we render inputs as a slice of IDs; order matters within a node.
// The caller is responsible for ensuring there are no illegal dependencies.
// In the context of the test harness, these are synthetic nodes.
//go:generate stringer -type KILCO08Node

type KILCO08Node struct {
	ID       string
	OpCost   int
	MemBytes int
	Inputs   []string
}

// KILCO08Graph is a collection of nodes indexed by ID.
// Missing IDs in Inputs indicate an error.
// A cycle in the dependency graph is considered an error as well.
//go:generate stringer -type KILCO08Graph

type KILCO08Graph map[string]KILCO08Node

// KILCO08ScheduleCostResult captures metrics for a deterministic topological schedule.
// OpCount is the sum of OpCost over all nodes.
// PeakBytes is the maximum number of bytes simultaneously live during traversal.
// BufferPressure is defined equal to PeakBytes for this simplified calculation.
// Any error encountered during analysis is returned via the Error field.
//go:generate stringer -type KILCO08ScheduleCostResult

type KILCO08ScheduleCostResult struct {
	OpCount        int
	PeakBytes      int
	BufferPressure int
	Error          string
}

// KilCO08CompareSchedules compares two evaluation orders for identical node sets
// and returns the cost metrics for each, ensuring no differences in semantics.
// It returns an error if the orders are not consistent with the same graph, contain
// missing nodes, or if a cycle is detected.
// The caller should pass the same graph for both orders.
// The function mandates a topological order: every node's inputs must appear
// before the node itself. If this invariant is violated, an error is returned.
func KilCO08CompareSchedules(order1, order2 []string, g KILCO08Graph) (KILCO08ScheduleCostResult, KILCO08ScheduleCostResult, error) {
	r1, err := kilco08ComputeScheduleCost(order1, g)
	if err != nil {
		return KILCO08ScheduleCostResult{}, KILCO08ScheduleCostResult{}, fmt.Errorf("order1: %w", err)
	}
	r2, err := kilco08ComputeScheduleCost(order2, g)
	if err != nil {
		return r1, KILCO08ScheduleCostResult{}, fmt.Errorf("order2: %w", err)
	}
	// Ensure both schedules involve the same set of nodes.
	if len(r1.Error)+len(r2.Error) > 0 {
		return r1, r2, errors.New("schedule error")
	}
	if !kilco08SameNodeSet(order1, order2) {
		return r1, r2, errors.New("node sets differ in orders")
	}
	return r1, r2, nil
}

// kilco08SameNodeSet checks if two orders contain the same nodes regardless of order.
func kilco08SameNodeSet(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	m := make(map[string]int, len(a))
	for _, id := range a {
		m[id]++
	}
	for _, id := range b {
		if _, ok := m[id]; !ok {
			return false
		}
		m[id]--
		if m[id] == 0 {
			delete(m, id)
		}
	}
	return len(m) == 0
}

// kilco08ComputeScheduleCost evaluates the cost metrics for a single order.
func kilco08ComputeScheduleCost(order []string, g KILCO08Graph) (KILCO08ScheduleCostResult, error) {
	// Precompute usage count for each node: number of downstream references.
	usage := make(map[string]int)
	for _, node := range g {
		for _, in := range node.Inputs {
			if _, ok := g[in]; !ok {
				return KILCO08ScheduleCostResult{}, fmt.Errorf("unknown input %s for node %s", in, node.ID)
			}
			usage[in]++
		}
	}

	liveBytes := 0
	peakBytes := 0
	opCount := 0
	executed := make(map[string]bool, len(order))

	for _, id := range order {
		node, ok := g[id]
		if !ok {
			return KILCO08ScheduleCostResult{}, fmt.Errorf("node %s not in graph", id)
		}
		if executed[id] {
			return KILCO08ScheduleCostResult{}, fmt.Errorf("duplicate execution of node %s", id)
		}
		// Ensure all inputs have been executed.
		for _, in := range node.Inputs {
			if !executed[in] {
				return KILCO08ScheduleCostResult{}, fmt.Errorf("node %s scheduled before its input %s", id, in)
			}
		}
		executed[id] = true
		opCount += node.OpCost
		liveBytes += node.MemBytes
		if liveBytes > peakBytes {
			peakBytes = liveBytes
		}
		// After processing inputs, decrement their usage and drop if no more dependents.
		for _, in := range node.Inputs {
			usage[in]--
			if usage[in] <= 0 {
				liveBytes -= g[in].MemBytes
			}
		}
		// Drop this node's memory if it has no remaining dependents.
		if usage[id] <= 0 {
			liveBytes -= node.MemBytes
		}
	}
	// Verify all nodes accounted for.
	if len(executed) != len(g) {
		return KILCO08ScheduleCostResult{}, errors.New("order does not cover all nodes")
	}
	return KILCO08ScheduleCostResult{OpCount: opCount, PeakBytes: peakBytes, BufferPressure: peakBytes}, nil
}
