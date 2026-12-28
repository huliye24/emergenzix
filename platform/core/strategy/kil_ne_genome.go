package strategy

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"math"
	"sort"
	"strings"
)

const KILNE01SchemaVersion = "kil-ne-genome.v0"
const KILNE01MaxNodes = 64
const KILNE01MaxEdges = 256
const KILNE01MaxParents = 8
const KILNE01MaxParameter = 10.0
const KILNE01MaxGeneration uint32 = 1000000

type KILNE01Role string

const (
	KILNE01Input  KILNE01Role = "input"
	KILNE01Hidden KILNE01Role = "hidden"
	KILNE01Output KILNE01Role = "output"
)

type KILNE01Activation string

const (
	KILNE01None   KILNE01Activation = "none"
	KILNE01Linear KILNE01Activation = "linear"
	KILNE01Tanh   KILNE01Activation = "tanh"
	KILNE01ReLU   KILNE01Activation = "relu"
)

type KILNE01Port struct{ Scalar, Unit string }
type KILNE01Node struct {
	ID         string
	Role       KILNE01Role
	FeatureID  string // only input
	Port       KILNE01Port
	Activation KILNE01Activation
	Bias       float64 // one bias per non-input scalar node, in its declared unit
}
type KILNE01Edge struct {
	ID, From, To string
	Weight       float64
}
type KILNE01Parent struct {
	GenomeSHA  string
	Generation uint32
}
type KILNE01Spec struct {
	SchemaVersion   string
	Generation      uint32
	Parents         []KILNE01Parent
	Nodes           []KILNE01Node
	Edges           []KILNE01Edge
	RequiredOutputs []string
}

// KILNE01Genome is immutable metadata, not an evaluator or inherited evidence.
type KILNE01Genome struct {
	spec  KILNE01Spec
	order []string
	sha   string
}

func KILNE01Copy(s KILNE01Spec) KILNE01Spec {
	s.Parents = append([]KILNE01Parent(nil), s.Parents...)
	s.Nodes = append([]KILNE01Node(nil), s.Nodes...)
	s.Edges = append([]KILNE01Edge(nil), s.Edges...)
	s.RequiredOutputs = append([]string(nil), s.RequiredOutputs...)
	return s
}
func (g *KILNE01Genome) KILNE01Snapshot() KILNE01Spec {
	if g == nil {
		return KILNE01Spec{}
	}
	return KILNE01Copy(g.spec)
}
func (g *KILNE01Genome) KILNE01TopologicalOrder() []string {
	if g == nil {
		return nil
	}
	return append([]string(nil), g.order...)
}
func (g *KILNE01Genome) KILNE01SHA() string {
	if g == nil {
		return ""
	}
	return g.sha
}
func (g *KILNE01Genome) KILNE01InheritsEvidence() bool { return false }
func KILNE01ID(s string) bool {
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
func KILNE01SHAVerifiedShape(s string) bool {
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
func KILNE01Parameter(x float64) bool {
	return !math.IsNaN(x) && !math.IsInf(x, 0) && math.Abs(x) <= KILNE01MaxParameter
}
func KILNE01PortValid(p KILNE01Port) bool {
	return p.Scalar == "FLOAT64" && (p.Unit == "DIMENSIONLESS" || p.Unit == "PRICE" || p.Unit == "VOLUME" || p.Unit == "SERIES")
}
func KILNE01Encode(b []byte, s string) []byte {
	b = binary.BigEndian.AppendUint16(b, uint16(len(s)))
	return append(b, s...)
}

// KILNE01Compile freezes unique scalar DAG metadata; weights are bounded
// synthetic caller-declared coefficients, never trained here. Unit-preserving
// edges, no cross-unit implicit sum. Tanh accepted only dimensionless.
// Parent generation references are structurally checked, not authenticated.
func KILNE01Compile(s KILNE01Spec) (*KILNE01Genome, error) {
	bad := func() (*KILNE01Genome, error) { return nil, errors.New("invalid KILNE01 frozen genome") }
	if s.SchemaVersion != KILNE01SchemaVersion || s.Generation > KILNE01MaxGeneration || len(s.Parents) > KILNE01MaxParents || len(s.Nodes) == 0 || len(s.Nodes) > KILNE01MaxNodes || len(s.Edges) > KILNE01MaxEdges || len(s.RequiredOutputs) == 0 || len(s.RequiredOutputs) > KILNE01MaxNodes {
		return bad()
	}
	if (s.Generation == 0) != (len(s.Parents) == 0) {
		return bad()
	}
	s = KILNE01Copy(s)
	sort.Slice(s.Parents, func(i, j int) bool { return s.Parents[i].GenomeSHA < s.Parents[j].GenomeSHA })
	var newest uint32
	for i, p := range s.Parents {
		if !KILNE01SHAVerifiedShape(p.GenomeSHA) || p.Generation >= s.Generation || (i > 0 && p.GenomeSHA == s.Parents[i-1].GenomeSHA) {
			return bad()
		}
		if p.Generation > newest {
			newest = p.Generation
		}
	}
	if s.Generation > 0 && newest+1 != s.Generation {
		return bad()
	}
	sort.Slice(s.Nodes, func(i, j int) bool { return s.Nodes[i].ID < s.Nodes[j].ID })
	idx := map[string]int{}
	features := map[string]bool{}
	inputs, outputs := 0, 0
	for i, n := range s.Nodes {
		if !KILNE01ID(n.ID) || !KILNE01PortValid(n.Port) || !KILNE01Parameter(n.Bias) {
			return bad()
		}
		if _, ok := idx[n.ID]; ok {
			return bad()
		}
		idx[n.ID] = i
		switch n.Role {
		case KILNE01Input:
			if !KILNE01ID(n.FeatureID) || features[n.FeatureID] || n.Activation != KILNE01None || n.Bias != 0 {
				return bad()
			}
			features[n.FeatureID] = true
			inputs++
		case KILNE01Hidden, KILNE01Output:
			if n.FeatureID != "" || (n.Activation != KILNE01Linear && n.Activation != KILNE01Tanh && n.Activation != KILNE01ReLU) || n.Activation == KILNE01Tanh && n.Port.Unit != "DIMENSIONLESS" {
				return bad()
			}
			if n.Role == KILNE01Output {
				outputs++
			}
		default:
			return bad()
		}
	}
	if inputs == 0 || outputs == 0 || outputs != len(s.RequiredOutputs) {
		return bad()
	}
	sort.Strings(s.RequiredOutputs)
	for i, id := range s.RequiredOutputs {
		j, ok := idx[id]
		if !ok || s.Nodes[j].Role != KILNE01Output || (i > 0 && id == s.RequiredOutputs[i-1]) {
			return bad()
		}
	}
	sort.Slice(s.Edges, func(i, j int) bool { return s.Edges[i].ID < s.Edges[j].ID })
	pairs := map[[2]string]bool{}
	indeg := make([]int, len(s.Nodes))
	next := make([][]int, len(s.Nodes))
	prev := make([][]int, len(s.Nodes))
	for i, e := range s.Edges {
		a, ao := idx[e.From]
		b, bo := idx[e.To]
		pair := [2]string{e.From, e.To}
		if !KILNE01ID(e.ID) || !ao || !bo || a == b || pairs[pair] || (i > 0 && e.ID == s.Edges[i-1].ID) || !KILNE01Parameter(e.Weight) || s.Nodes[a].Role == KILNE01Output || s.Nodes[b].Role == KILNE01Input || s.Nodes[a].Port != s.Nodes[b].Port {
			return bad()
		}
		pairs[pair] = true
		indeg[b]++
		next[a] = append(next[a], b)
		prev[b] = append(prev[b], a)
	}
	for i, n := range s.Nodes {
		if n.Role != KILNE01Input && indeg[i] == 0 {
			return bad()
		}
		if n.Role != KILNE01Output && len(next[i]) == 0 {
			return bad()
		}
	}
	order := make([]string, 0, len(s.Nodes))
	used := make([]bool, len(s.Nodes))
	// Nodes sorted by ID; choose the least currently ready node deterministically.
	for len(order) < len(s.Nodes) {
		k := -1
		for i := range s.Nodes {
			if !used[i] && indeg[i] == 0 {
				k = i
				break
			}
		}
		if k < 0 {
			return bad()
		}
		used[k] = true
		order = append(order, s.Nodes[k].ID)
		for _, i := range next[k] {
			indeg[i]--
		}
	}
	// Every node must reach one required output; input reachability follows
	// acyclic topology and requiring every non-input to have an incoming edge.
	reaches := make([]bool, len(s.Nodes))
	for _, id := range s.RequiredOutputs {
		reaches[idx[id]] = true
	}
	for j := len(order) - 1; j >= 0; j-- {
		i := idx[order[j]]
		if reaches[i] {
			for _, k := range prev[i] {
				reaches[k] = true
			}
		}
	}
	for _, v := range reaches {
		if !v {
			return bad()
		}
	}
	// Canonical typed, length-prefixed binary representation. All exact
	// binary64 bits, schema, generation and parent identities are bound.
	b := KILNE01Encode(nil, "KILNE01_GENOME")
	b = KILNE01Encode(b, s.SchemaVersion)
	b = binary.BigEndian.AppendUint32(b, s.Generation)
	b = binary.BigEndian.AppendUint16(b, uint16(len(s.Parents)))
	for _, p := range s.Parents {
		b = KILNE01Encode(b, p.GenomeSHA)
		b = binary.BigEndian.AppendUint32(b, p.Generation)
	}
	b = binary.BigEndian.AppendUint16(b, uint16(len(s.Nodes)))
	for _, n := range s.Nodes {
		for _, x := range []string{n.ID, string(n.Role), n.FeatureID, n.Port.Scalar, n.Port.Unit, string(n.Activation)} {
			b = KILNE01Encode(b, x)
		}
		b = binary.BigEndian.AppendUint64(b, math.Float64bits(n.Bias))
	}
	b = binary.BigEndian.AppendUint16(b, uint16(len(s.Edges)))
	for _, e := range s.Edges {
		b = KILNE01Encode(b, e.ID)
		b = KILNE01Encode(b, e.From)
		b = KILNE01Encode(b, e.To)
		b = binary.BigEndian.AppendUint64(b, math.Float64bits(e.Weight))
	}
	b = binary.BigEndian.AppendUint16(b, uint16(len(s.RequiredOutputs)))
	for _, id := range s.RequiredOutputs {
		b = KILNE01Encode(b, id)
	}
	h := sha256.Sum256(b)
	return &KILNE01Genome{spec: s, order: order, sha: hex.EncodeToString(h[:])}, nil
}
