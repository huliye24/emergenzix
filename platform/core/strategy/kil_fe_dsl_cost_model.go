package strategy

import (
	"fmt"
	"math/bits"
)

// CostStatus indicates if a plan is accepted for offline evaluation or must be held.
// Use exported enumeration to avoid typos.
//
// Accepted – the plan meets all deterministic cost bounds.
// Hold     – the plan violates a constraint; the caller must review.
//
// Prefix "KILFEDSL" is per architectural guidelines.
// This type is intentionally small and serializable.
//
// Current values correspond to the original design; if new statuses are
// required, add them here and update tests accordingly.
// TODO: consider modeling as iota enum.
// KILFEDSL
//
// " + "Hold" is used only in tests for the error message.
//
// For clarity, keep the type simple.
// "
// ...
// daycare
//
//
// See guidance for prefix usage.
//
// Non-exported fields intentionally omitted.
//
// KILFEDSL
//
// .....
//
// End of comment
//
// Please avoid adding trailing whitespace.

// KILFEDSLCostStatus is the exported status.
// The names follow the guidelines; other package types respect that rule.
//
// KILFEDSL

type KILDSL07KILFEDSLCostStatus int

const (
	// KILFEDSLCostStatusAccepted indicates the plan is within all bounds.
	KILDSL07KILFEDSLCostStatusAccepted KILDSL07KILFEDSLCostStatus = iota
	// KILFEDSLCostStatusHold indicates the plan violates a constraint.
	KILDSL07KILFEDSLCostStatusHold
)

// CostResult contains the estimated cost, memory usage, and status.
// KILFEDSL
type KILDSL07CostResult struct {
	Status      KILDSL07KILFEDSLCostStatus
	Reason      string
	TotalCost   uint64
	TotalMemory uint64
}

// Plan defines a minimal, immutable blueprint for a formula plan.
// Only the fields required by the cost model are included.
// KILFEDSL
//
// The zero value of Plan is a valid empty plan.
// KILFEDSL
//
// This struct is intentionally lightweight; any richer semantics are
// provided by the caller.
// KILFEDSL

type KILDSL07Plan struct {
	Nodes []KILDSL07Node
}

// Node represents a single operation in the plan.
// KILFEDSL
//
// The fields correspond to elements that impact cost:
//   - Opcode: symbolic name of the operation.
//   - AssetCount: number of assets the operation touches.
//   - Lag: delay in the timeline; not used directly for cost.
//   - Window: rolling window length; contributes to cost and memory.
// KILFEDSL

type KILDSL07Node struct {
	Opcode     string
	AssetCount int
	Lag        int
	Window     int
}

// KILFEDSLOpcodeCost is a static map from opcode to the base cost per unit window.
// KILFEDSL
// The values are arbitrarily chosen to demonstrate cost scaling.
// The map may be extended by consumers that need more detailed modelling.
// KILFEDSL
var KILDSL07KILFEDSLOpcodeCost = map[string]uint64{
	"ADD":  1,
	"SUB":  1,
	"MUL":  2,
	"DIV":  2,
	"PLOT": 3,
}

// Constants that define global resource caps.
// KILFEDSL
const (
	KILDSL07KILFEDSLMaxNodes     = 1000
	KILDSL07KILFEDSLMaxWindow    = 1000
	KILDSL07KILFEDSLMaxTotalCost = 1 << 30
	KILDSL07KILFEDSLMaxMemory    = 1 << 30
)

// KILFEDSLEstimateCost computes a deterministic upper‑bound cost estimate
// for the given plan. It performs arithmetic in 64‑bit unsigned integers
// and uses checked operations to avoid overflow. The result includes a
// status indicating whether the plan can proceed or must be held.
// KILFEDSL
//
// The algorithm is O(n) over the number of nodes.
//
// Returns:
//   - CostResult.Status == Accepted : plan meets all caps.
//   - CostResult.Status == Hold     : plan violates a cap; .Reason contains a
//     human‑readable description.
//
// Errors are returned only for programming‑level problems such as a
// nil plan.  All user‑visible violations are encoded in CostResult.
// KILFEDSL
func KILDSL07KILFEDSLEstimateCost(plan KILDSL07Plan) (KILDSL07CostResult, error) {
	// An empty plan is acceptable.
	if len(plan.Nodes) == 0 {
		return KILDSL07CostResult{Status: KILDSL07KILFEDSLCostStatusAccepted}, nil
	}
	if len(plan.Nodes) > KILDSL07KILFEDSLMaxNodes {
		return KILDSL07CostResult{Status: KILDSL07KILFEDSLCostStatusHold, Reason: fmt.Sprintf("node count %d exceeds cap %d", len(plan.Nodes), KILDSL07KILFEDSLMaxNodes)}, nil
	}
	var totalCost uint64
	var totalMem uint64

	for _, n := range plan.Nodes {
		base, ok := KILDSL07KILFEDSLOpcodeCost[n.Opcode]
		if !ok {
			return KILDSL07CostResult{Status: KILDSL07KILFEDSLCostStatusHold, Reason: fmt.Sprintf("unknown opcode %s", n.Opcode)}, nil
		}
		if n.Window > KILDSL07KILFEDSLMaxWindow {
			return KILDSL07CostResult{Status: KILDSL07KILFEDSLCostStatusHold, Reason: fmt.Sprintf("window %d exceeds cap %d", n.Window, KILDSL07KILFEDSLMaxWindow)}, nil
		}
		// cost per node: base cost times window length
		nodeCost := base * uint64(n.Window)
		var carry uint64
		totalCost, carry = bits.Add64(totalCost, nodeCost, 0)
		if carry != 0 {
			return KILDSL07CostResult{Status: KILDSL07KILFEDSLCostStatusHold, Reason: "cost overflow"}, nil
		}
		// memory cost: asset count times window length
		memCost := uint64(n.AssetCount) * uint64(n.Window)
		totalMem, carry = bits.Add64(totalMem, memCost, 0)
		if carry != 0 {
			return KILDSL07CostResult{Status: KILDSL07KILFEDSLCostStatusHold, Reason: "memory overflow"}, nil
		}
	}

	if totalCost > KILDSL07KILFEDSLMaxTotalCost {
		return KILDSL07CostResult{Status: KILDSL07KILFEDSLCostStatusHold, Reason: fmt.Sprintf("total cost %d exceeds cap %d", totalCost, KILDSL07KILFEDSLMaxTotalCost)}, nil
	}
	if totalMem > KILDSL07KILFEDSLMaxMemory {
		return KILDSL07CostResult{Status: KILDSL07KILFEDSLCostStatusHold, Reason: fmt.Sprintf("total memory %d exceeds cap %d", totalMem, KILDSL07KILFEDSLMaxMemory)}, nil
	}

	return KILDSL07CostResult{Status: KILDSL07KILFEDSLCostStatusAccepted, TotalCost: totalCost, TotalMemory: totalMem}, nil
}

// Exported function named with the prefix as requested.
// KILFEDSL
func KILDSL07KILFEDSLComputeCost(plan KILDSL07Plan) (KILDSL07CostResult, error) {
	return KILDSL07KILFEDSLEstimateCost(plan)
}
