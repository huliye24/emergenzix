package strategy

import (
	"errors"
	"math"
	"sort"
)

type KILNE02Op uint8

const (
	KILNE02Feature KILNE02Op = iota
	KILNE02Linear
	KILNE02Tanh
	KILNE02ReLU
)

const (
	KILNE02MaxNodes      = 4096
	KILNE02MaxEdges      = 65536
	KILNE02MaxOutputs    = 256
	KILNE02StatusScore   = "SCORE"
	KILNE02StatusAbstain = "ABSTAIN"
	KILNE02StatusInvalid = "INVALID"
)

// KILNE02Node is a scalar DAG operation. Linear uses Weight*sum(inputs)+Bias;
// Tanh and ReLU operate on sum(inputs), with zero Weight/Bias declarations.
// Feature nodes have no inputs, zero parameters, and require frozen evidence.
type KILNE02Node struct {
	ID           uint64
	Op           KILNE02Op
	Inputs       []uint64
	Weight, Bias float64
}
type KILNE02Plan struct {
	Nodes   []KILNE02Node // supplied topological order
	Outputs []uint64
}
type KILNE02FeatureValue struct {
	ID          uint64
	Value       float64
	AvailableAt int64 // positive UTC epoch ticks in the same unit as cutoff
	Present     bool
}
type KILNE02Score struct {
	ID    uint64
	Value float64
}
type KILNE02Result struct {
	Status, Reason                 string
	EvidenceID                     uint64
	Scores                         []KILNE02Score
	Nodes, Edges, RequiredFeatures int
}

func KILNE02finite(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }

// KILNE02Forward validates the whole supplied plan before accessing feature
// payloads. Every declared feature is required. All scalar operations are
// finite binary64, with deterministic depth/ID node execution and ascending-ID operand accumulation;
// every intermediate is checked before any activation can mask overflow.
// This is a score-only diagnostic, never a sizing or execution action.
func KILNE02Forward(plan KILNE02Plan, features []KILNE02FeatureValue, cutoff int64) (KILNE02Result, error) {
	invalid := func(reason string) (KILNE02Result, error) {
		return KILNE02Result{Status: KILNE02StatusInvalid, Reason: reason}, errors.New(reason)
	}
	if len(plan.Nodes) == 0 || len(plan.Nodes) > KILNE02MaxNodes || len(plan.Outputs) == 0 || len(plan.Outputs) > KILNE02MaxOutputs || len(features) > KILNE02MaxNodes {
		return invalid("invalid dimension or work cap")
	}
	edges := 0
	for _, node := range plan.Nodes {
		if len(node.Inputs) > KILNE02MaxNodes || len(node.Inputs) > KILNE02MaxEdges-edges {
			return invalid("edge/work cap")
		}
		edges += len(node.Inputs)
	}
	index := make(map[uint64]int, len(plan.Nodes))
	required := make([]uint64, 0)
	operands := make([][]uint64, len(plan.Nodes))
	depth := make([]int, len(plan.Nodes))
	for i, node := range plan.Nodes {
		if node.ID == 0 {
			return invalid("zero node identity")
		}
		if _, ok := index[node.ID]; ok {
			return invalid("duplicate node identity")
		}
		if !KILNE02finite(node.Weight) || !KILNE02finite(node.Bias) {
			return invalid("nonfinite parameter")
		}
		switch node.Op {
		case KILNE02Feature:
			if len(node.Inputs) != 0 || node.Weight != 0 || node.Bias != 0 {
				return invalid("feature shape")
			}
			required = append(required, node.ID)
		case KILNE02Linear:
			if len(node.Inputs) == 0 {
				return invalid("linear shape")
			}
		case KILNE02Tanh, KILNE02ReLU:
			if len(node.Inputs) == 0 || node.Weight != 0 || node.Bias != 0 {
				return invalid("activation shape")
			}
		default:
			return invalid("unknown operation")
		}
		ordered := append([]uint64(nil), node.Inputs...)
		sort.Slice(ordered, func(a, b int) bool { return ordered[a] < ordered[b] })
		for j, id := range ordered {
			pos, ok := index[id]
			if !ok {
				return invalid("missing or nonpreceding operand")
			}
			if depth[pos]+1 > depth[i] {
				depth[i] = depth[pos] + 1
			}
			if j > 0 && id == ordered[j-1] {
				return invalid("duplicate operand")
			}
		}
		operands[i] = ordered
		index[node.ID] = i
	}
	if len(required) == 0 {
		return invalid("no declared features")
	}
	outputs := append([]uint64(nil), plan.Outputs...)
	sort.Slice(outputs, func(i, j int) bool { return outputs[i] < outputs[j] })
	for i, id := range outputs {
		if _, ok := index[id]; !ok || (i > 0 && outputs[i-1] == id) {
			return invalid("missing or duplicate output")
		}
	}
	sort.Slice(required, func(i, j int) bool { return required[i] < required[j] })
	out := KILNE02Result{Nodes: len(plan.Nodes), Edges: edges, RequiredFeatures: len(required)}
	abstain := func(reason string, id uint64) (KILNE02Result, error) {
		out.Status, out.Reason, out.EvidenceID = KILNE02StatusAbstain, reason, id
		return out, nil
	}
	byID := make(map[uint64]KILNE02FeatureValue, len(features))
	for _, f := range features {
		pos, ok := index[f.ID]
		if !ok || plan.Nodes[pos].Op != KILNE02Feature {
			return invalid("unexpected feature identity")
		}
		if _, ok := byID[f.ID]; ok {
			return invalid("duplicate feature identity")
		}
		if f.AvailableAt < 0 {
			return invalid("negative feature availability")
		}
		byID[f.ID] = f
	}
	if cutoff < 0 {
		return invalid("negative decision cutoff")
	}
	if cutoff == 0 {
		return abstain("UNKNOWN_DECISION_CUTOFF", 0)
	}
	for _, id := range required {
		f, ok := byID[id]
		if !ok || !f.Present || f.AvailableAt == 0 {
			return abstain("UNKNOWN_REQUIRED_FEATURE", id)
		}
		if f.AvailableAt > cutoff {
			return abstain("UNKNOWN_FUTURE_FEATURE", id)
		}
		if !KILNE02finite(f.Value) {
			return abstain("UNKNOWN_NONFINITE_FEATURE", id)
		}
	}
	// The supplied order has already been checked for topological validity.
	// Depth is the longest path from any source, hence independent of which
	// valid topological order the caller used. Execute in (depth,ID) order:
	// this also stabilizes evidence attribution when multiple nodes overflow.
	order := make([]int, len(plan.Nodes))
	for i := range order {
		order[i] = i
	}
	sort.Slice(order, func(i, j int) bool {
		a, b := order[i], order[j]
		if depth[a] != depth[b] {
			return depth[a] < depth[b]
		}
		return plan.Nodes[a].ID < plan.Nodes[b].ID
	})
	values := make([]float64, len(plan.Nodes))
	for _, i := range order {
		node := plan.Nodes[i]
		if node.Op == KILNE02Feature {
			values[i] = byID[node.ID].Value
			continue
		}
		sum := 0.0
		for _, id := range operands[i] {
			sum += values[index[id]]
			if !KILNE02finite(sum) {
				return abstain("UNKNOWN_ARITHMETIC_OVERFLOW", node.ID)
			}
		}
		var score float64
		switch node.Op {
		case KILNE02Linear:
			// Explicit binary64 conversion prevents fusion from hiding the
			// required separately checked product before bias addition.
			product := float64(sum * node.Weight)
			if !KILNE02finite(product) {
				return abstain("UNKNOWN_ARITHMETIC_OVERFLOW", node.ID)
			}
			score = product + node.Bias
		case KILNE02Tanh:
			score = math.Tanh(sum)
		case KILNE02ReLU:
			score = math.Max(0, sum)
		}
		if !KILNE02finite(score) {
			return abstain("UNKNOWN_ARITHMETIC_OVERFLOW", node.ID)
		}
		values[i] = score
	}
	out.Status = KILNE02StatusScore
	out.Scores = make([]KILNE02Score, len(outputs))
	for i, id := range outputs {
		out.Scores[i] = KILNE02Score{id, values[index[id]]}
	}
	return out, nil
}
