package kilne

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sort"
)

var (
	ErrTemporalLeak      = errors.New("feature observation not available at decision time")
	ErrInvalidSnapshot   = errors.New("invalid frozen feature snapshot")
	ErrNonFinite         = errors.New("non-finite value")
	ErrInvalidActivation = errors.New("invalid activation")
)

// FeatureValue carries both the value and the time at which it was actually
// available. KnownAt must be <= DecisionTime; a later KnownAt is a temporal leak
// even when it precedes the label window end.
type FeatureValue struct {
	Value   float64 `json:"value"`
	KnownAt int64   `json:"known_at"`
	Missing bool    `json:"missing,omitempty"`
}

// FeatureSnapshot is caller-supplied frozen evidence. No evaluator fetches or
// fills data from a clock, network or future rows.
type FeatureSnapshot struct {
	DecisionTime int64                   `json:"decision_time"`
	Values       map[string]FeatureValue `json:"values"`
}

// Evaluation is a research signal only. It contains no order, leverage,
// account or risk-approval authority.
type Evaluation struct {
	GenomeID        string   `json:"genome_id"`
	GenomeSHA256    string   `json:"genome_sha256"`
	DecisionTime    int64    `json:"decision_time"`
	Direction       float64  `json:"direction"`
	Confidence      float64  `json:"confidence"`
	Abstain         bool     `json:"abstain"`
	Status          string   `json:"status"`
	MissingFeatures []string `json:"missing_features,omitempty"`
	UsedFeatures    []string `json:"used_features,omitempty"`
	NodeCount       int      `json:"node_count"`
	EdgeCount       int      `json:"edge_count"`
}

// EvidenceHash is a deterministic hash of the evaluation result.
func (e Evaluation) EvidenceHash() (string, error) {
	b, err := json.Marshal(e)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:]), nil
}

func activationValue(a Activation, x float64) (float64, error) {
	switch a {
	case ActivationIdentity:
		return x, nil
	case ActivationReLU:
		return math.Max(0, x), nil
	case ActivationTanh:
		return math.Tanh(x), nil
	case ActivationSigmoid:
		if x >= 0 {
			z := math.Exp(-x)
			return 1 / (1 + z), nil
		}
		z := math.Exp(x)
		return z / (1 + z), nil
	default:
		return 0, ErrInvalidActivation
	}
}

func clamp(x, lo, hi float64) float64 {
	return math.Max(lo, math.Min(hi, x))
}

// Evaluate runs deterministic forward evaluation over a frozen snapshot. It
// rejects any future observation, any non-finite value, cycles and unknown
// nodes; missing required features produce an explicit ABSTAIN result.
func Evaluate(g Genome, snapshot FeatureSnapshot) (Evaluation, error) {
	out := Evaluation{GenomeID: g.GenomeID, NodeCount: len(g.Nodes), EdgeCount: len(g.Edges), DecisionTime: snapshot.DecisionTime}
	if err := g.Validate(); err != nil {
		return out, err
	}
	hash, err := g.Hash()
	if err != nil {
		return out, err
	}
	out.GenomeSHA256 = hash
	if snapshot.DecisionTime <= 0 {
		return out, errors.New("decision_time must be > 0")
	}
	if snapshot.Values == nil {
		return out, fmt.Errorf("%w: values map is nil", ErrInvalidSnapshot)
	}

	// Validate all caller-supplied observations and reject any future data.
	// Checking the whole snapshot (even extras) is intentionally conservative.
	keys := make([]string, 0, len(snapshot.Values))
	for id := range snapshot.Values {
		keys = append(keys, id)
	}
	sort.Strings(keys)
	for _, id := range keys {
		fv := snapshot.Values[id]
		if fv.KnownAt > snapshot.DecisionTime {
			return out, fmt.Errorf("%w: feature %s known_at=%d decision=%d", ErrTemporalLeak, id, fv.KnownAt, snapshot.DecisionTime)
		}
		if fv.KnownAt <= 0 && !fv.Missing {
			return out, fmt.Errorf("%w: feature %s has no positive known_at", ErrInvalidSnapshot, id)
		}
		if !fv.Missing && !finite(fv.Value) {
			return out, fmt.Errorf("%w: feature %s value", ErrNonFinite, id)
		}
	}

	featureValues := map[string]float64{}
	missing := []string{}
	used := map[string]struct{}{}
	for _, f := range g.Features {
		fv, ok := snapshot.Values[f.ID]
		if !ok || fv.Missing || fv.KnownAt <= 0 {
			missing = append(missing, f.ID)
			continue
		}
		if fv.KnownAt > snapshot.DecisionTime {
			return out, fmt.Errorf("%w: feature %s", ErrTemporalLeak, f.ID)
		}
		if !finite(fv.Value) {
			return out, fmt.Errorf("%w: feature %s", ErrNonFinite, f.ID)
		}
		featureValues[f.ID] = fv.Value
		used[f.ID] = struct{}{}
	}
	sort.Strings(missing)
	out.MissingFeatures = missing
	out.UsedFeatures = make([]string, 0, len(used))
	for id := range used {
		out.UsedFeatures = append(out.UsedFeatures, id)
	}
	sort.Strings(out.UsedFeatures)
	if len(missing) > 0 {
		out.Abstain = true
		out.Status = "ABSTAIN"
		out.Direction = 0
		out.Confidence = 0
		return out, nil
	}

	// Deterministic topological order.
	nodes := map[string]Node{}
	for _, n := range g.Nodes {
		nodes[n.ID] = n
	}
	incoming := map[string][]Edge{}
	indegree := map[string]int{}
	for _, e := range g.Edges {
		incoming[e.To] = append(incoming[e.To], e)
		indegree[e.To]++
	}
	for id := range incoming {
		sort.Slice(incoming[id], func(i, j int) bool { return incoming[id][i].ID < incoming[id][j].ID })
	}
	ready := make([]string, 0)
	for id, n := range nodes {
		if n.Kind == NodeInput && indegree[id] == 0 {
			ready = append(ready, id)
		}
	}
	sort.Strings(ready)
	values := map[string]float64{}
	order := make([]string, 0, len(nodes))
	for len(ready) > 0 {
		id := ready[0]
		ready = ready[1:]
		order = append(order, id)
		n := nodes[id]
		var v float64
		switch n.Kind {
		case NodeInput:
			v = featureValues[n.FeatureID]
		case NodeLinear:
			v = n.Bias
			for _, e := range incoming[id] {
				v += e.Weight * values[e.From]
			}
			if !finite(v) {
				return out, fmt.Errorf("%w: node %s", ErrNonFinite, id)
			}
		case NodeActivation:
			if len(incoming[id]) != 1 {
				return out, errors.New("invalid activation indegree")
			}
			var err error
			v, err = activationValue(n.Activation, values[incoming[id][0].From])
			if err != nil {
				return out, err
			}
			if !finite(v) {
				return out, fmt.Errorf("%w: node %s", ErrNonFinite, id)
			}
		case NodeOutput:
			if len(incoming[id]) != 1 {
				return out, errors.New("invalid output indegree")
			}
			v = values[incoming[id][0].From]
			if !finite(v) {
				return out, fmt.Errorf("%w: output %s", ErrNonFinite, id)
			}
		}
		values[id] = v
		// Add next nodes deterministically.
		for _, e := range g.Edges {
			if e.From != id {
				continue
			}
			indegree[e.To]--
			if indegree[e.To] == 0 {
				ready = append(ready, e.To)
				sort.Strings(ready)
			}
		}
	}
	if len(order) != len(nodes) {
		return out, errors.New("cycle or unreachable node during evaluation")
	}

	dr, okD := values[OutputDirectionID]
	cf, okC := values[OutputConfidenceID]
	ab, okA := values[OutputAbstainID]
	if !okD || !okC || !okA {
		return out, errors.New("missing fixed outputs")
	}
	out.Direction = clamp(dr, -1, 1)
	out.Confidence = clamp(cf, 0, 1)
	out.Abstain = ab >= 0.5
	if out.Abstain {
		out.Status = "ABSTAIN"
	} else {
		out.Status = "OK"
	}
	return out, nil
}
