package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"sort"
	"strconv"
	"strings"
)

const KILNE04MaxNodes = 64
const KILNE04MaxEdges = 256
const KILNE04MaxCandidates = 8192
const KILNE04MaxAttempts = 8192
const KILNE04Schema = "kil-ne-topology.v0"

type KILNE04Node struct{ ID, Role, FeatureID, Scalar, Unit, Activation string }
type KILNE04Edge struct{ ID, From, To string }
type KILNE04Graph struct {
	Schema          string
	Nodes           []KILNE04Node
	Edges           []KILNE04Edge
	RequiredOutputs []string
}
type KILNE04Request struct {
	Scope, ParentGenomeSHA, ExpectedTopologySHA, Kind string
	Seed                                              uint64
	Graph                                             KILNE04Graph
}
type KILNE04Operation struct{ Kind, TargetID, From, To, Activation string }
type KILNE04Result struct {
	Status, ParentGenomeSHA, ParentTopologySHA, ChildTopologySHA, InnovationID string
	Seed                                                                       uint64
	Candidates, Attempted, Rejected                                            int
	Operation                                                                  KILNE04Operation
	Child                                                                      KILNE04Graph
	InheritedEvidence                                                          bool
}

func kilNE04ID(s string) bool {
	if len(s) == 0 || len(s) > 64 {
		return false
	}
	for i, c := range []byte(s) {
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || i > 0 && (c >= '0' && c <= '9' || c == '_' || c == '-' || c == '.' || c == ':') {
			continue
		}
		return false
	}
	return true
}
func kilNE04SHA(s string) bool {
	if len(s) != 64 || s == strings.Repeat("0", 64) {
		return false
	}
	for _, c := range []byte(s) {
		if !(c >= 'a' && c <= 'f' || c >= '0' && c <= '9') {
			return false
		}
	}
	return true
}
func kilNE04Hash(v any) string {
	b, e := json.Marshal(v)
	if e != nil {
		return ""
	}
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}
func kilNE04Copy(g KILNE04Graph) KILNE04Graph {
	g.Nodes = append([]KILNE04Node(nil), g.Nodes...)
	g.Edges = append([]KILNE04Edge(nil), g.Edges...)
	g.RequiredOutputs = append([]string(nil), g.RequiredOutputs...)
	return g
}

// Canonical standalone descriptor, not NE01's full weight/lineage genome
// hash. Adapter must independently bind the descriptor to its parent.
func kilNE04Canonical(g KILNE04Graph) (KILNE04Graph, bool) {
	if g.Schema != KILNE04Schema || len(g.Nodes) == 0 || len(g.Nodes) > KILNE04MaxNodes || len(g.Edges) > KILNE04MaxEdges || len(g.RequiredOutputs) == 0 || len(g.RequiredOutputs) > KILNE04MaxNodes {
		return KILNE04Graph{}, false
	}
	g = kilNE04Copy(g)
	sort.Slice(g.Nodes, func(i, j int) bool { return g.Nodes[i].ID < g.Nodes[j].ID })
	sort.Slice(g.Edges, func(i, j int) bool { return g.Edges[i].ID < g.Edges[j].ID })
	sort.Strings(g.RequiredOutputs)
	by := map[string]int{}
	features := map[string]bool{}
	input, output := 0, 0
	for i, v := range g.Nodes {
		if !kilNE04ID(v.ID) || v.Scalar != "FLOAT64" || (v.Unit != "DIMENSIONLESS" && v.Unit != "PRICE" && v.Unit != "VOLUME" && v.Unit != "SERIES") {
			return KILNE04Graph{}, false
		}
		if _, ok := by[v.ID]; ok {
			return KILNE04Graph{}, false
		}
		by[v.ID] = i
		if v.Role == "input" {
			if !kilNE04ID(v.FeatureID) || features[v.FeatureID] || v.Activation != "none" {
				return KILNE04Graph{}, false
			}
			features[v.FeatureID] = true
			input++
		} else if v.Role == "hidden" || v.Role == "output" {
			if v.FeatureID != "" || (v.Activation != "linear" && v.Activation != "tanh" && v.Activation != "relu") || v.Activation == "tanh" && v.Unit != "DIMENSIONLESS" {
				return KILNE04Graph{}, false
			}
			if v.Role == "output" {
				output++
			}
		} else {
			return KILNE04Graph{}, false
		}
	}
	if input == 0 || output != len(g.RequiredOutputs) {
		return KILNE04Graph{}, false
	}
	for i, id := range g.RequiredOutputs {
		j, ok := by[id]
		if !ok || g.Nodes[j].Role != "output" || (i > 0 && id == g.RequiredOutputs[i-1]) {
			return KILNE04Graph{}, false
		}
	}
	indeg := make([]int, len(g.Nodes))
	next := make([][]int, len(g.Nodes))
	back := make([][]int, len(g.Nodes))
	pairs := map[[2]string]bool{}
	for i, e := range g.Edges {
		a, ao := by[e.From]
		b, bo := by[e.To]
		k := [2]string{e.From, e.To}
		if !kilNE04ID(e.ID) || !ao || !bo || a == b || pairs[k] || (i > 0 && e.ID == g.Edges[i-1].ID) || g.Nodes[a].Role == "output" || g.Nodes[b].Role == "input" || g.Nodes[a].Unit != g.Nodes[b].Unit {
			return KILNE04Graph{}, false
		}
		pairs[k] = true
		indeg[b]++
		next[a] = append(next[a], b)
		back[b] = append(back[b], a)
	}
	for i, v := range g.Nodes {
		if v.Role != "input" && indeg[i] == 0 {
			return KILNE04Graph{}, false
		}
		if v.Role != "output" && len(next[i]) == 0 {
			return KILNE04Graph{}, false
		}
	}
	queue := []int{}
	for i, n := range indeg {
		if n == 0 {
			queue = append(queue, i)
		}
	}
	for i := 0; i < len(queue); i++ {
		for _, j := range next[queue[i]] {
			indeg[j]--
			if indeg[j] == 0 {
				queue = append(queue, j)
			}
		}
	}
	if len(queue) != len(g.Nodes) {
		return KILNE04Graph{}, false
	}
	reach := make([]bool, len(g.Nodes))
	for _, id := range g.RequiredOutputs {
		reach[by[id]] = true
	}
	for i := len(queue) - 1; i >= 0; i-- {
		j := queue[i]
		if reach[j] {
			for _, k := range back[j] {
				reach[k] = true
			}
		}
	}
	for _, v := range reach {
		if !v {
			return KILNE04Graph{}, false
		}
	}
	return g, true
}
func KILNE04TopologySHA(g KILNE04Graph) (string, error) {
	v, ok := kilNE04Canonical(g)
	if !ok {
		return "", errors.New("invalid KILNE04 topology")
	}
	return kilNE04Hash(v), nil
}
func kilNE04IO(g KILNE04Graph) string {
	v := []KILNE04Node{}
	for _, n := range g.Nodes {
		if n.Role != "hidden" {
			v = append(v, n)
		}
	}
	return kilNE04Hash(struct {
		Nodes   []KILNE04Node
		Outputs []string
	}{v, g.RequiredOutputs})
}
func kilNE04Innovation(parent, top string, op KILNE04Operation) string {
	return kilNE04Hash(struct {
		Domain, Parent, Topology string
		Op                       KILNE04Operation
	}{"KILNE04_INNOVATION", parent, top, op})
}
func kilNE04Apply(g KILNE04Graph, op KILNE04Operation, innovation string) (KILNE04Graph, bool) {
	g = kilNE04Copy(g)
	nodeID := "n_" + innovation[:48]
	edgeID := func(k string) string { return "e_" + kilNE04Hash(struct{ ID, Slot string }{innovation, k})[:48] }
	findNode := func(id string) (KILNE04Node, bool) {
		for _, x := range g.Nodes {
			if x.ID == id {
				return x, true
			}
		}
		return KILNE04Node{}, false
	}
	findEdge := func(id string) (KILNE04Edge, bool) {
		for _, x := range g.Edges {
			if x.ID == id {
				return x, true
			}
		}
		return KILNE04Edge{}, false
	}
	removeEdge := func(id string) {
		v := g.Edges[:0]
		for _, e := range g.Edges {
			if e.ID != id {
				v = append(v, e)
			}
		}
		g.Edges = v
	}
	switch op.Kind {
	case "ADD_EDGE":
		g.Edges = append(g.Edges, KILNE04Edge{edgeID("new"), op.From, op.To})
	case "REMOVE_EDGE":
		if _, ok := findEdge(op.TargetID); !ok {
			return KILNE04Graph{}, false
		}
		removeEdge(op.TargetID)
	case "SPLIT_EDGE", "ADD_HIDDEN":
		e, ok := findEdge(op.TargetID)
		if !ok {
			return KILNE04Graph{}, false
		}
		a, ok := findNode(e.From)
		if !ok {
			return KILNE04Graph{}, false
		}
		if op.Kind == "SPLIT_EDGE" {
			removeEdge(e.ID)
		}
		g.Nodes = append(g.Nodes, KILNE04Node{nodeID, "hidden", "", a.Scalar, a.Unit, "linear"})
		g.Edges = append(g.Edges, KILNE04Edge{edgeID("in"), e.From, nodeID}, KILNE04Edge{edgeID("out"), nodeID, e.To})
	case "REMOVE_HIDDEN":
		n, ok := findNode(op.TargetID)
		if !ok || n.Role != "hidden" {
			return KILNE04Graph{}, false
		}
		nodes := g.Nodes[:0]
		for _, v := range g.Nodes {
			if v.ID != n.ID {
				nodes = append(nodes, v)
			}
		}
		g.Nodes = nodes
		edges := g.Edges[:0]
		for _, v := range g.Edges {
			if v.From != n.ID && v.To != n.ID {
				edges = append(edges, v)
			}
		}
		g.Edges = edges
	case "REPLACE_ACTIVATION":
		ok := false
		for i, n := range g.Nodes {
			if n.ID == op.TargetID && n.Role == "hidden" && n.Activation != op.Activation {
				g.Nodes[i].Activation = op.Activation
				ok = true
			}
		}
		if !ok {
			return KILNE04Graph{}, false
		}
	default:
		return KILNE04Graph{}, false
	}
	return kilNE04Canonical(g)
}

// KILNE04Propose searches bounded deterministic topology edits and returns
// at most one candidate. No model weights, inference, mutation of parent,
// evidence inheritance, or trade/risk action. An adapter must assign/verify
// any weights (including identity-preserving edge split) separately.
func KILNE04Propose(p KILNE04Request) (KILNE04Result, error) {
	bad := func() (KILNE04Result, error) {
		return KILNE04Result{Status: "INVALID"}, errors.New("invalid KILNE04 frozen parent or request")
	}
	if p.Scope != "SYNTHETIC_OFFLINE" || !kilNE04SHA(p.ParentGenomeSHA) || !kilNE04SHA(p.ExpectedTopologySHA) {
		return bad()
	}
	switch p.Kind {
	case "ANY", "ADD_EDGE", "REMOVE_EDGE", "ADD_HIDDEN", "REMOVE_HIDDEN", "REPLACE_ACTIVATION", "SPLIT_EDGE":
	default:
		return bad()
	}
	g, ok := kilNE04Canonical(p.Graph)
	if !ok {
		return bad()
	}
	top := kilNE04Hash(g)
	if top != p.ExpectedTopologySHA {
		return bad()
	}
	r := KILNE04Result{Status: "UNKNOWN_NO_COMPATIBLE_EDIT", ParentGenomeSHA: p.ParentGenomeSHA, ParentTopologySHA: top, Seed: p.Seed}
	ops := []KILNE04Operation{}
	add := func(o KILNE04Operation) {
		if p.Kind == "ANY" || p.Kind == o.Kind {
			ops = append(ops, o)
		}
	}
	pair := map[[2]string]bool{}
	for _, e := range g.Edges {
		pair[[2]string{e.From, e.To}] = true
	}
	for _, a := range g.Nodes {
		for _, b := range g.Nodes {
			if a.ID != b.ID && a.Role != "output" && b.Role != "input" && a.Unit == b.Unit && !pair[[2]string{a.ID, b.ID}] && len(g.Edges) < KILNE04MaxEdges {
				add(KILNE04Operation{Kind: "ADD_EDGE", From: a.ID, To: b.ID})
			}
		}
	}
	for _, e := range g.Edges {
		add(KILNE04Operation{Kind: "REMOVE_EDGE", TargetID: e.ID})
		if len(g.Nodes) < KILNE04MaxNodes && len(g.Edges) < KILNE04MaxEdges {
			add(KILNE04Operation{Kind: "SPLIT_EDGE", TargetID: e.ID})
		}
		if len(g.Nodes) < KILNE04MaxNodes && len(g.Edges) <= KILNE04MaxEdges-2 {
			add(KILNE04Operation{Kind: "ADD_HIDDEN", TargetID: e.ID})
		}
	}
	for _, n := range g.Nodes {
		if n.Role == "hidden" {
			add(KILNE04Operation{Kind: "REMOVE_HIDDEN", TargetID: n.ID})
			for _, a := range []string{"linear", "relu", "tanh"} {
				if a != n.Activation && (a != "tanh" || n.Unit == "DIMENSIONLESS") {
					add(KILNE04Operation{Kind: "REPLACE_ACTIVATION", TargetID: n.ID, Activation: a})
				}
			}
		}
	}
	if len(ops) > KILNE04MaxCandidates {
		return bad()
	}
	r.Candidates = len(ops)
	type kilNE04Ranked struct {
		op               KILNE04Operation
		innovation, rank string
	}
	ranked := make([]kilNE04Ranked, len(ops))
	for i, o := range ops {
		id := kilNE04Innovation(p.ParentGenomeSHA, top, o)
		ranked[i] = kilNE04Ranked{o, id, kilNE04Hash(struct{ Seed, Innovation string }{strconv.FormatUint(p.Seed, 10), id})}
	}
	sort.Slice(ranked, func(i, j int) bool {
		if ranked[i].rank != ranked[j].rank {
			return ranked[i].rank < ranked[j].rank
		}
		return ranked[i].innovation < ranked[j].innovation
	})
	io := kilNE04IO(g)
	for _, v := range ranked {
		if r.Attempted >= KILNE04MaxAttempts {
			r.Status = "UNKNOWN_WORK_BUDGET"
			return r, nil
		}
		r.Attempted++
		child, ok := kilNE04Apply(g, v.op, v.innovation)
		if !ok || kilNE04IO(child) != io || kilNE04Hash(child) == top {
			r.Rejected++
			continue
		}
		r.Child = child
		r.ChildTopologySHA = kilNE04Hash(child)
		r.Operation = v.op
		r.InnovationID = v.innovation
		r.Status = "EDIT_PROPOSED_NOT_EVIDENCE"
		return r, nil
	}
	return r, nil
}
