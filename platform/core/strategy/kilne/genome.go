package kilne

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
)

const (
	GenomeSchemaVersion = "kilne-genome.v0"

	OutputDirectionID  = "output_direction"
	OutputConfidenceID = "output_confidence"
	OutputAbstainID    = "output_abstain"

	MaxGenomeNodes    = 64
	MaxGenomeEdges    = 128
	MaxGenomeFeatures = 32
	MaxAbsWeight      = 10.0
	MaxAbsBias        = 10.0
	MaxGeneration     = 1_000_000
)

type ValueType string

const (
	TypeSignal     ValueType = "signal"
	TypeDirection  ValueType = "direction"
	TypeConfidence ValueType = "confidence"
	TypeAbstain    ValueType = "abstain"
)

type NodeKind string

const (
	NodeInput      NodeKind = "input"
	NodeLinear     NodeKind = "linear"
	NodeActivation NodeKind = "activation"
	NodeOutput     NodeKind = "output"
)

type Activation string

const (
	ActivationIdentity Activation = "identity"
	ActivationReLU     Activation = "relu"
	ActivationTanh     Activation = "tanh"
	ActivationSigmoid  Activation = "sigmoid"
)

// FeatureRef is a required input feature and its approved version. Availability
// is checked at evaluation time against DecisionTime, never against label end.
type FeatureRef struct {
	ID      string `json:"id"`
	Version string `json:"version,omitempty"`
}

// Node is a typed operation. Only input, linear, activation and output nodes
// exist in v0; outputs are fixed research signals, never orders/risk decisions.
type Node struct {
	ID         string     `json:"id"`
	Kind       NodeKind   `json:"kind"`
	FeatureID  string     `json:"feature_id,omitempty"`
	Bias       float64    `json:"bias,omitempty"`
	Activation Activation `json:"activation,omitempty"`
	OutputType ValueType  `json:"output_type,omitempty"`
}

// Edge carries a finite bounded weight and has an ID for mutation targeting.
type Edge struct {
	ID     string  `json:"id"`
	From   string  `json:"from"`
	To     string  `json:"to"`
	Weight float64 `json:"weight"`
}

// Genome is an immutable typed strategy gene (all operations return clones).
type Genome struct {
	SchemaVersion string       `json:"schema_version"`
	GenomeID      string       `json:"genome_id"`
	ParentIDs     []string     `json:"parent_ids"`
	Generation    int          `json:"generation"`
	Features      []FeatureRef `json:"features"`
	Nodes         []Node       `json:"nodes"`
	Edges         []Edge       `json:"edges"`
}

func (g Genome) Clone() Genome {
	out := Genome{
		SchemaVersion: g.SchemaVersion,
		GenomeID:      g.GenomeID,
		Generation:    g.Generation,
	}
	out.ParentIDs = append([]string(nil), g.ParentIDs...)
	out.Features = append([]FeatureRef(nil), g.Features...)
	out.Nodes = append([]Node(nil), g.Nodes...)
	out.Edges = append([]Edge(nil), g.Edges...)
	return out
}

func validActivation(a Activation) bool {
	switch a {
	case ActivationIdentity, ActivationReLU, ActivationTanh, ActivationSigmoid:
		return true
	default:
		return false
	}
}

func validOutputType(t ValueType) bool {
	return t == TypeDirection || t == TypeConfidence || t == TypeAbstain
}

func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

func (g Genome) Validate() error {
	if g.SchemaVersion != GenomeSchemaVersion {
		return fmt.Errorf("unsupported genome schema %q", g.SchemaVersion)
	}
	if strings.TrimSpace(g.GenomeID) == "" {
		return errors.New("genome_id is empty")
	}
	if len(g.GenomeID) > 160 {
		return errors.New("genome_id too long")
	}
	if g.Generation < 0 || g.Generation > MaxGeneration {
		return fmt.Errorf("generation %d out of range", g.Generation)
	}
	if len(g.Features) == 0 || len(g.Features) > MaxGenomeFeatures {
		return fmt.Errorf("features count %d outside 1..%d", len(g.Features), MaxGenomeFeatures)
	}
	seenFeatures := map[string]struct{}{}
	for _, f := range g.Features {
		if strings.TrimSpace(f.ID) == "" {
			return errors.New("feature id is empty")
		}
		if _, ok := seenFeatures[f.ID]; ok {
			return fmt.Errorf("duplicate feature %q", f.ID)
		}
		seenFeatures[f.ID] = struct{}{}
	}
	if len(g.Nodes) < 3 || len(g.Nodes) > MaxGenomeNodes {
		return fmt.Errorf("nodes count %d outside 3..%d", len(g.Nodes), MaxGenomeNodes)
	}
	if len(g.Edges) > MaxGenomeEdges {
		return fmt.Errorf("edges count %d exceeds %d", len(g.Edges), MaxGenomeEdges)
	}
	seenParents := map[string]struct{}{}
	for _, p := range g.ParentIDs {
		if strings.TrimSpace(p) == "" {
			return errors.New("parent id is empty")
		}
		if p == g.GenomeID {
			return errors.New("genome cannot be its own parent")
		}
		if _, ok := seenParents[p]; ok {
			return fmt.Errorf("duplicate parent id %q", p)
		}
		seenParents[p] = struct{}{}
	}

	nodes := map[string]Node{}
	seenNodeIDs := map[string]struct{}{}
	outputKinds := map[ValueType]string{
		TypeDirection: OutputDirectionID, TypeConfidence: OutputConfidenceID, TypeAbstain: OutputAbstainID,
	}
	for _, n := range g.Nodes {
		if strings.TrimSpace(n.ID) == "" {
			return errors.New("node id is empty")
		}
		if _, ok := seenNodeIDs[n.ID]; ok {
			return fmt.Errorf("duplicate node id %q", n.ID)
		}
		seenNodeIDs[n.ID] = struct{}{}
		if !finite(n.Bias) || math.Abs(n.Bias) > MaxAbsBias {
			return fmt.Errorf("node %s has invalid bias", n.ID)
		}
		switch n.Kind {
		case NodeInput:
			if strings.TrimSpace(n.FeatureID) == "" {
				return fmt.Errorf("input node %s requires feature_id", n.ID)
			}
			if _, ok := seenFeatures[n.FeatureID]; !ok {
				return fmt.Errorf("input node %s uses undeclared feature %q", n.ID, n.FeatureID)
			}
			if n.Bias != 0 || n.Activation != "" || (n.OutputType != "" && n.OutputType != TypeSignal) {
				return fmt.Errorf("input node %s has invalid fields", n.ID)
			}
		case NodeLinear:
			if n.FeatureID != "" || n.Activation != "" || (n.OutputType != "" && n.OutputType != TypeSignal) {
				return fmt.Errorf("linear node %s has invalid fields", n.ID)
			}
		case NodeActivation:
			if !validActivation(n.Activation) || n.FeatureID != "" || n.Bias != 0 || (n.OutputType != "" && n.OutputType != TypeSignal) {
				return fmt.Errorf("activation node %s has invalid fields", n.ID)
			}
		case NodeOutput:
			if !validOutputType(n.OutputType) || n.FeatureID != "" || n.Activation != "" || n.Bias != 0 {
				return fmt.Errorf("output node %s has invalid fields", n.ID)
			}
			expectedID, ok := outputKinds[n.OutputType]
			if !ok || n.ID != expectedID {
				return fmt.Errorf("output node %s has wrong fixed id/type", n.ID)
			}
		default:
			return fmt.Errorf("node %s has unknown kind %q", n.ID, n.Kind)
		}
		nodes[n.ID] = n
	}
	for _, id := range []string{OutputDirectionID, OutputConfidenceID, OutputAbstainID} {
		n, ok := nodes[id]
		if !ok || n.Kind != NodeOutput {
			return fmt.Errorf("missing fixed output node %s", id)
		}
	}
	for id, n := range nodes {
		if n.Kind == NodeOutput {
			if id != OutputDirectionID && id != OutputConfidenceID && id != OutputAbstainID {
				return fmt.Errorf("unexpected output node %s", id)
			}
		}
	}

	seenEdgeIDs := map[string]struct{}{}
	seenPair := map[string]struct{}{}
	indegree := map[string]int{}
	outgoing := map[string][]string{}
	for _, e := range g.Edges {
		if strings.TrimSpace(e.ID) == "" {
			return errors.New("edge id is empty")
		}
		if _, ok := seenEdgeIDs[e.ID]; ok {
			return fmt.Errorf("duplicate edge id %q", e.ID)
		}
		seenEdgeIDs[e.ID] = struct{}{}
		from, okFrom := nodes[e.From]
		to, okTo := nodes[e.To]
		if !okFrom || !okTo {
			return fmt.Errorf("edge %s references unknown node", e.ID)
		}
		if e.From == e.To {
			return fmt.Errorf("self edge %s", e.ID)
		}
		pair := e.From + "->" + e.To
		if _, ok := seenPair[pair]; ok {
			return fmt.Errorf("duplicate edge pair %s", pair)
		}
		seenPair[pair] = struct{}{}
		if !finite(e.Weight) || math.Abs(e.Weight) > MaxAbsWeight {
			return fmt.Errorf("edge %s has invalid weight", e.ID)
		}
		if from.Kind == NodeOutput {
			return fmt.Errorf("output node %s cannot have outgoing edge", e.From)
		}
		if to.Kind == NodeInput {
			return fmt.Errorf("input node %s cannot have incoming edge", e.To)
		}
		// Outputs consume exactly one signal; all other nodes consume signals.
		indegree[e.To]++
		outgoing[e.From] = append(outgoing[e.From], e.To)
	}
	for id, n := range nodes {
		deg := indegree[id]
		switch n.Kind {
		case NodeInput:
			if deg != 0 {
				return fmt.Errorf("input node %s has indegree %d", id, deg)
			}
		case NodeLinear:
			if deg == 0 {
				return fmt.Errorf("linear node %s has no input", id)
			}
		case NodeActivation:
			if deg != 1 {
				return fmt.Errorf("activation node %s must have indegree 1, got %d", id, deg)
			}
		case NodeOutput:
			if deg != 1 {
				return fmt.Errorf("output node %s must have indegree 1, got %d", id, deg)
			}
		}
	}

	// Deterministic Kahn topological check: rejects cycles, unknown refs and
	// disconnected non-input nodes.
	ready := make([]string, 0, len(nodes))
	remaining := map[string]int{}
	for id, n := range nodes {
		remaining[id] = indegree[id]
		if n.Kind == NodeInput && indegree[id] == 0 {
			ready = append(ready, id)
		}
	}
	sort.Strings(ready)
	visited := 0
	for len(ready) > 0 {
		id := ready[0]
		ready = ready[1:]
		visited++
		for _, next := range outgoing[id] {
			remaining[next]--
			if remaining[next] == 0 {
				ready = append(ready, next)
				sort.Strings(ready)
			}
		}
	}
	if visited != len(nodes) {
		return errors.New("genome contains a cycle or unreachable node")
	}
	return nil
}

// CanonicalBytes returns deterministic JSON with sorted lineage, features,
// nodes and edges. The genome ID is part of the identity/hash.
func (g Genome) CanonicalBytes() ([]byte, error) {
	if err := g.Validate(); err != nil {
		return nil, err
	}
	c := g.Clone()
	sort.Strings(c.ParentIDs)
	sort.Slice(c.Features, func(i, j int) bool {
		if c.Features[i].ID != c.Features[j].ID {
			return c.Features[i].ID < c.Features[j].ID
		}
		return c.Features[i].Version < c.Features[j].Version
	})
	sort.Slice(c.Nodes, func(i, j int) bool { return c.Nodes[i].ID < c.Nodes[j].ID })
	sort.Slice(c.Edges, func(i, j int) bool { return c.Edges[i].ID < c.Edges[j].ID })
	return json.Marshal(c)
}

// Hash returns the SHA-256 of CanonicalBytes.
func (g Genome) Hash() (string, error) {
	b, err := g.CanonicalBytes()
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:]), nil
}
