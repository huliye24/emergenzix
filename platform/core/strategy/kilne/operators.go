package kilne

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"math/rand"
	"sort"
)

type MutationKind string

const (
	MutateWeight         MutationKind = "adjust_weight"
	MutateBias           MutationKind = "adjust_bias"
	MutateActivation     MutationKind = "change_activation"
	MutateFeature        MutationKind = "replace_feature"
	MutateAddActivation  MutationKind = "add_activation"
	MutateRemoveActivate MutationKind = "remove_activation"
	MutateAddEdge        MutationKind = "add_edge"
	MutateRemoveEdge     MutationKind = "remove_edge"
)

var AllMutationKinds = []MutationKind{
	MutateWeight, MutateBias, MutateActivation, MutateFeature,
	MutateAddActivation, MutateRemoveActivate, MutateAddEdge, MutateRemoveEdge,
}

type OperatorConfig struct {
	MaxNodes     int
	MaxEdges     int
	MaxFeatures  int
	MaxAbsWeight float64
	MaxAbsBias   float64
	WeightDelta  float64
	BiasDelta    float64
}

func DefaultOperatorConfig() OperatorConfig {
	return OperatorConfig{
		MaxNodes: MaxGenomeNodes, MaxEdges: MaxGenomeEdges, MaxFeatures: MaxGenomeFeatures,
		MaxAbsWeight: MaxAbsWeight, MaxAbsBias: MaxAbsBias, WeightDelta: 0.25, BiasDelta: 0.25,
	}
}

func (c OperatorConfig) validate() error {
	if c.MaxNodes < 3 || c.MaxNodes > MaxGenomeNodes || c.MaxEdges < 0 || c.MaxEdges > MaxGenomeEdges ||
		c.MaxFeatures < 1 || c.MaxFeatures > MaxGenomeFeatures || !finite(c.MaxAbsWeight) ||
		c.MaxAbsWeight <= 0 || c.MaxAbsWeight > MaxAbsWeight || !finite(c.MaxAbsBias) ||
		c.MaxAbsBias <= 0 || c.MaxAbsBias > MaxAbsBias || !finite(c.WeightDelta) ||
		c.WeightDelta < 0 || !finite(c.BiasDelta) || c.BiasDelta < 0 {
		return errors.New("invalid operator config")
	}
	return nil
}

func childID(parents []string, seed int64, tag string) string {
	ids := append([]string(nil), parents...)
	sort.Strings(ids)
	h := sha256.New()
	h.Write([]byte(tag))
	for _, id := range ids {
		h.Write([]byte{0})
		h.Write([]byte(id))
	}
	h.Write([]byte(fmt.Sprintf(":%d", seed)))
	return "g-" + hex.EncodeToString(h.Sum(nil))[:20]
}

func nextID(prefix string, used map[string]bool) string {
	for i := 1; ; i++ {
		id := fmt.Sprintf("%s_%d", prefix, i)
		if !used[id] {
			return id
		}
	}
}

func nodeIDs(g Genome) (map[string]Node, []string) {
	m := map[string]Node{}
	ids := make([]string, 0, len(g.Nodes))
	for _, n := range g.Nodes {
		m[n.ID] = n
		ids = append(ids, n.ID)
	}
	sort.Strings(ids)
	return m, ids
}

func edgeIDs(g Genome) (map[string]Edge, []string) {
	m := map[string]Edge{}
	ids := make([]string, 0, len(g.Edges))
	for _, e := range g.Edges {
		m[e.ID] = e
		ids = append(ids, e.ID)
	}
	sort.Strings(ids)
	return m, ids
}

func hasPath(edges []Edge, from, to string) bool {
	adj := map[string][]string{}
	for _, e := range edges {
		adj[e.From] = append(adj[e.From], e.To)
	}
	for k := range adj {
		sort.Strings(adj[k])
	}
	stack := []string{from}
	seen := map[string]bool{from: true}
	for len(stack) > 0 {
		cur := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if cur == to {
			return true
		}
		for _, next := range adj[cur] {
			if !seen[next] {
				seen[next] = true
				stack = append(stack, next)
			}
		}
	}
	return false
}

func finishChild(parent Genome, child Genome, seed int64, tag string) (Genome, error) {
	child.SchemaVersion = parent.SchemaVersion
	child.ParentIDs = []string{parent.GenomeID}
	child.Generation = parent.Generation + 1
	child.GenomeID = childID(child.ParentIDs, seed, tag)
	if err := child.Validate(); err != nil {
		return Genome{}, err
	}
	ph, err := parent.Hash()
	if err != nil {
		return Genome{}, err
	}
	ch, err := child.Hash()
	if err != nil {
		return Genome{}, err
	}
	if ph == ch {
		return Genome{}, errors.New("mutation produced an identical genome")
	}
	return child, nil
}

// ApplyMutation applies exactly one deterministic typed operator to a clone.
// Parent is never modified. Invalid/no-op operations return an error.
func ApplyMutation(parent Genome, kind MutationKind, seed int64, cfg OperatorConfig) (Genome, error) {
	if err := parent.Validate(); err != nil {
		return Genome{}, err
	}
	if err := cfg.validate(); err != nil {
		return Genome{}, err
	}
	if parent.Generation >= MaxGeneration {
		return Genome{}, errors.New("generation limit reached")
	}
	rng := rand.New(rand.NewSource(seed))
	child := parent.Clone()
	switch kind {
	case MutateWeight:
		_, ids := edgeIDs(child)
		if len(ids) == 0 {
			return Genome{}, errors.New("no edges to adjust")
		}
		target := ids[rng.Intn(len(ids))]
		for i := range child.Edges {
			if child.Edges[i].ID != target {
				continue
			}
			delta := (rng.Float64()*2 - 1) * cfg.WeightDelta
			nw := clamp(child.Edges[i].Weight+delta, -cfg.MaxAbsWeight, cfg.MaxAbsWeight)
			if nw == child.Edges[i].Weight {
				nw = clamp(child.Edges[i].Weight+cfg.WeightDelta, -cfg.MaxAbsWeight, cfg.MaxAbsWeight)
				if nw == child.Edges[i].Weight {
					return Genome{}, errors.New("weight mutation no-op")
				}
			}
			child.Edges[i].Weight = nw
			return finishChild(parent, child, seed, string(kind))
		}
		return Genome{}, errors.New("edge not found")
	case MutateBias:
		nodes, ids := nodeIDs(child)
		candidates := []string{}
		for _, id := range ids {
			if nodes[id].Kind == NodeLinear {
				candidates = append(candidates, id)
			}
		}
		if len(candidates) == 0 {
			return Genome{}, errors.New("no linear node to adjust")
		}
		target := candidates[rng.Intn(len(candidates))]
		for i := range child.Nodes {
			if child.Nodes[i].ID != target {
				continue
			}
			delta := (rng.Float64()*2 - 1) * cfg.BiasDelta
			nb := clamp(child.Nodes[i].Bias+delta, -cfg.MaxAbsBias, cfg.MaxAbsBias)
			if nb == child.Nodes[i].Bias {
				nb = clamp(child.Nodes[i].Bias+cfg.BiasDelta, -cfg.MaxAbsBias, cfg.MaxAbsBias)
				if nb == child.Nodes[i].Bias {
					return Genome{}, errors.New("bias mutation no-op")
				}
			}
			child.Nodes[i].Bias = nb
			return finishChild(parent, child, seed, string(kind))
		}
		return Genome{}, errors.New("node not found")
	case MutateActivation:
		nodes, ids := nodeIDs(child)
		candidates := []string{}
		for _, id := range ids {
			if nodes[id].Kind == NodeActivation {
				candidates = append(candidates, id)
			}
		}
		if len(candidates) == 0 {
			return Genome{}, errors.New("no activation node")
		}
		target := candidates[rng.Intn(len(candidates))]
		options := []Activation{ActivationIdentity, ActivationReLU, ActivationTanh, ActivationSigmoid}
		for i := range child.Nodes {
			if child.Nodes[i].ID != target {
				continue
			}
			choices := []Activation{}
			for _, a := range options {
				if a != child.Nodes[i].Activation {
					choices = append(choices, a)
				}
			}
			child.Nodes[i].Activation = choices[rng.Intn(len(choices))]
			return finishChild(parent, child, seed, string(kind))
		}
		return Genome{}, errors.New("node not found")
	case MutateFeature:
		nodes, ids := nodeIDs(child)
		candidates := []string{}
		for _, id := range ids {
			if nodes[id].Kind == NodeInput {
				candidates = append(candidates, id)
			}
		}
		if len(candidates) == 0 {
			return Genome{}, errors.New("no input node")
		}
		target := candidates[rng.Intn(len(candidates))]
		features := make([]string, 0, len(child.Features))
		for _, f := range child.Features {
			features = append(features, f.ID)
		}
		sort.Strings(features)
		for i := range child.Nodes {
			if child.Nodes[i].ID != target {
				continue
			}
			choices := []string{}
			for _, f := range features {
				if f != child.Nodes[i].FeatureID {
					choices = append(choices, f)
				}
			}
			if len(choices) == 0 {
				return Genome{}, errors.New("no compatible replacement feature")
			}
			child.Nodes[i].FeatureID = choices[rng.Intn(len(choices))]
			return finishChild(parent, child, seed, string(kind))
		}
		return Genome{}, errors.New("node not found")
	case MutateAddActivation:
		if len(child.Nodes) >= cfg.MaxNodes || len(child.Edges)+1 > cfg.MaxEdges {
			return Genome{}, errors.New("structure budget exceeded")
		}
		_, ids := edgeIDs(child)
		candidates := []string{}
		for _, id := range ids {
			for _, e := range child.Edges {
				if e.ID == id {
					candidates = append(candidates, id)
					break
				}
			}
		}
		if len(candidates) == 0 {
			return Genome{}, errors.New("no edge to split")
		}
		target := candidates[rng.Intn(len(candidates))]
		var old Edge
		for _, e := range child.Edges {
			if e.ID == target {
				old = e
				break
			}
		}
		usedNodes := map[string]bool{}
		for _, n := range child.Nodes {
			usedNodes[n.ID] = true
		}
		newNodeID := nextID("n", usedNodes)
		usedEdges := map[string]bool{}
		for _, e := range child.Edges {
			usedEdges[e.ID] = true
		}
		e1 := nextID("e", usedEdges)
		usedEdges[e1] = true
		e2 := nextID("e", usedEdges)
		filtered := make([]Edge, 0, len(child.Edges))
		for _, e := range child.Edges {
			if e.ID != target {
				filtered = append(filtered, e)
			}
		}
		child.Edges = filtered
		child.Nodes = append(child.Nodes, Node{ID: newNodeID, Kind: NodeActivation, Activation: ActivationTanh})
		child.Edges = append(child.Edges,
			Edge{ID: e1, From: old.From, To: newNodeID, Weight: 1},
			Edge{ID: e2, From: newNodeID, To: old.To, Weight: old.Weight},
		)
		return finishChild(parent, child, seed, string(kind))
	case MutateRemoveActivate:
		return removeActivation(parent, seed, cfg)
	case MutateAddEdge:
		if len(child.Edges) >= cfg.MaxEdges {
			return Genome{}, errors.New("edge budget exceeded")
		}
		nodes, ids := nodeIDs(child)
		type pair struct{ from, to string }
		pairs := []pair{}
		for _, from := range ids {
			if nodes[from].Kind == NodeOutput {
				continue
			}
			for _, to := range ids {
				if nodes[to].Kind != NodeLinear {
					continue
				}
				if from == to || hasPath(child.Edges, to, from) {
					continue
				}
				exists := false
				for _, e := range child.Edges {
					if e.From == from && e.To == to {
						exists = true
						break
					}
				}
				if !exists {
					pairs = append(pairs, pair{from, to})
				}
			}
		}
		if len(pairs) == 0 {
			return Genome{}, errors.New("no valid edge to add")
		}
		p := pairs[rng.Intn(len(pairs))]
		used := map[string]bool{}
		for _, e := range child.Edges {
			used[e.ID] = true
		}
		child.Edges = append(child.Edges, Edge{ID: nextID("e", used), From: p.from, To: p.to, Weight: (rng.Float64()*2 - 1) * 0.5})
		return finishChild(parent, child, seed, string(kind))
	case MutateRemoveEdge:
		_, ids := edgeIDs(child)
		for range ids {
			for idx := range child.Edges {
				trial := child.Clone()
				trial.Edges = append(trial.Edges[:idx], trial.Edges[idx+1:]...)
				if err := trial.Validate(); err == nil {
					child = trial
					return finishChild(parent, child, seed, string(kind))
				}
			}
		}
		return Genome{}, errors.New("no removable edge")
	default:
		return Genome{}, fmt.Errorf("unknown mutation kind %q", kind)
	}
}

func removeActivation(parent Genome, seed int64, cfg OperatorConfig) (Genome, error) {
	child := parent.Clone()
	nodes, ids := nodeIDs(child)
	candidates := []string{}
	for _, id := range ids {
		if nodes[id].Kind == NodeActivation {
			candidates = append(candidates, id)
		}
	}
	if len(candidates) == 0 {
		return Genome{}, errors.New("no activation node to remove")
	}
	for _, target := range candidates {
		trial := parent.Clone()
		incoming := []Edge{}
		outgoing := []Edge{}
		for _, e := range trial.Edges {
			if e.To == target {
				incoming = append(incoming, e)
			}
			if e.From == target {
				outgoing = append(outgoing, e)
			}
		}
		if len(incoming) != 1 {
			continue
		}
		usedEdges := map[string]bool{}
		for _, e := range trial.Edges {
			usedEdges[e.ID] = true
		}
		newEdges := []Edge{}
		ok := true
		for _, out := range outgoing {
			w := clamp(incoming[0].Weight*out.Weight, -cfg.MaxAbsWeight, cfg.MaxAbsWeight)
			for _, e := range trial.Edges {
				if e.From == incoming[0].From && e.To == out.To {
					ok = false
					break
				}
			}
			if !ok {
				break
			}
			newEdges = append(newEdges, Edge{ID: nextID("e", usedEdges), From: incoming[0].From, To: out.To, Weight: w})
			usedEdges[newEdges[len(newEdges)-1].ID] = true
		}
		if !ok {
			continue
		}
		filtered := make([]Edge, 0, len(trial.Edges))
		for _, e := range trial.Edges {
			if e.From != target && e.To != target {
				filtered = append(filtered, e)
			}
		}
		filtered = append(filtered, newEdges...)
		trial.Edges = filtered
		newNodes := make([]Node, 0, len(trial.Nodes)-1)
		for _, n := range trial.Nodes {
			if n.ID != target {
				newNodes = append(newNodes, n)
			}
		}
		trial.Nodes = newNodes
		if err := trial.Validate(); err == nil {
			child = trial
			return finishChild(parent, child, seed, "simplify")
		}
	}
	return Genome{}, errors.New("no removable activation node")
}

// Simplify returns a new genome with one activation node structurally bypassed.
func Simplify(parent Genome, seed int64, cfg OperatorConfig) (Genome, error) {
	if err := parent.Validate(); err != nil {
		return Genome{}, err
	}
	if err := cfg.validate(); err != nil {
		return Genome{}, err
	}
	return removeActivation(parent, seed, cfg)
}

// Mutate chooses a deterministic valid operator from the allowed set. It makes
// bounded attempts and never mutates the parent. The chosen kind is returned.
func Mutate(parent Genome, seed int64, cfg OperatorConfig) (Genome, MutationKind, error) {
	if err := parent.Validate(); err != nil {
		return Genome{}, "", err
	}
	if err := cfg.validate(); err != nil {
		return Genome{}, "", err
	}
	rng := rand.New(rand.NewSource(seed))
	starts := rng.Perm(len(AllMutationKinds))
	for _, start := range starts {
		for offset := 0; offset < len(AllMutationKinds); offset++ {
			kind := AllMutationKinds[(start+offset)%len(AllMutationKinds)]
			child, err := ApplyMutation(parent, kind, seed, cfg)
			if err == nil {
				return child, kind, nil
			}
		}
	}
	return Genome{}, "", errors.New("no valid bounded mutation")
}

// Crossover performs bounded homologous crossover. Parents must have the same
// feature set and node interface; only weights/activations are mixed, and the
// child is validated as a new genome.
func Crossover(a, b Genome, seed int64, cfg OperatorConfig) (Genome, error) {
	if err := a.Validate(); err != nil {
		return Genome{}, err
	}
	if err := b.Validate(); err != nil {
		return Genome{}, err
	}
	if err := cfg.validate(); err != nil {
		return Genome{}, err
	}
	if len(a.Features) != len(b.Features) {
		return Genome{}, errors.New("crossover parents have different feature sets")
	}
	for i := range a.Features {
		if a.Features[i] != b.Features[i] {
			return Genome{}, errors.New("crossover parents have different feature sets")
		}
	}
	na, nb := map[string]Node{}, map[string]Node{}
	for _, n := range a.Nodes {
		na[n.ID] = n
	}
	for _, n := range b.Nodes {
		nb[n.ID] = n
	}
	if len(na) != len(nb) {
		return Genome{}, errors.New("crossover parents have different node interfaces")
	}
	for id, n := range na {
		m, ok := nb[id]
		if !ok || n.Kind != m.Kind || n.FeatureID != m.FeatureID || n.OutputType != m.OutputType {
			return Genome{}, errors.New("crossover parents have different node interfaces")
		}
	}
	rng := rand.New(rand.NewSource(seed))
	child := a.Clone()
	// Mix homologous edge weights by endpoint identity.
	for i := range child.Edges {
		be := Edge{}
		found := false
		for _, e := range b.Edges {
			if e.From == child.Edges[i].From && e.To == child.Edges[i].To {
				be = e
				found = true
				break
			}
		}
		if found && rng.Intn(2) == 0 {
			child.Edges[i].Weight = be.Weight
		}
	}
	for i := range child.Nodes {
		if child.Nodes[i].Kind != NodeActivation {
			continue
		}
		if bn, ok := nb[child.Nodes[i].ID]; ok && rng.Intn(2) == 0 {
			child.Nodes[i].Activation = bn.Activation
		}
	}
	child.ParentIDs = []string{a.GenomeID, b.GenomeID}
	sort.Strings(child.ParentIDs)
	child.Generation = int(math.Max(float64(a.Generation), float64(b.Generation))) + 1
	child.GenomeID = childID(child.ParentIDs, seed, "crossover")
	if err := child.Validate(); err != nil {
		return Genome{}, err
	}
	ah, _ := a.Hash()
	bh, _ := b.Hash()
	ch, _ := child.Hash()
	if ch == ah || ch == bh {
		return Genome{}, errors.New("crossover produced parent-equivalent genome")
	}
	return child, nil
}
