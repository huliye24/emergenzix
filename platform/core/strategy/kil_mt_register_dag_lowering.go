package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math"
	"strings"
	"time"
	"unicode/utf8"
)

const KILMT04MaxNodes = 4096
const KILMT04MaxEdges = 8192
const KILMT04MaxWarmup = 4096
const KILMT04MaxText = 128

var KILMT04Invalid = errors.New("KILMT04 INVALID")
var KILMT04Unknown = errors.New("KILMT04 UNKNOWN")

// A register reference names the exact live pre-instruction definition.
// Version is its one-based instruction index, not the mutable register name.
type KILMT04Ref struct {
	Register string
	Version  int
}
type KILMT04Type struct {
	Kind string
	Unit [3]int8
}
type KILMT04Feature struct {
	ID, Schema, Version  string
	Type                 KILMT04Type
	EventAt, AvailableAt time.Time
	AvailableBars        int
}
type KILMT04RegisterInstruction struct {
	Dest, Op                                 string
	OpVersion                                int
	Srcs                                     []KILMT04Ref
	Type                                     KILMT04Type
	LiteralBits                              uint64
	FeatureID, FeatureSchema, FeatureVersion string
	Window                                   int
}
type KILMT04RegisterProgram struct {
	Instructions                  []KILMT04RegisterInstruction
	Features                      []KILMT04Feature
	Cutoff                        time.Time
	Output                        KILMT04Ref
	AllowOrphans                  bool
	MaxNodes, MaxEdges, MaxWarmup int
}
type KILMT04DagNode struct {
	Definition  KILMT04Ref
	Op          string
	OpVersion   int
	Type        KILMT04Type
	Srcs        []int
	LiteralBits uint64
	Feature     *KILMT04Feature
	Window      int
	Warmup      int
	Reachable   bool
}
type KILMT04Receipt struct {
	Schema                        string
	Cutoff                        time.Time
	Output                        int
	OutputDefinition              KILMT04Ref
	AllowOrphans                  bool
	MaxNodes, MaxEdges, MaxWarmup int
	Nodes                         []KILMT04DagNode
}
type KILMT04Dag struct {
	receipt KILMT04Receipt
	digest  string
}

func KILMT04Text(s string) bool {
	if len(s) == 0 || len(s) > KILMT04MaxText || strings.TrimSpace(s) != s || !utf8.ValidString(s) {
		return false
	}
	for _, r := range s {
		if r < 32 || r == 127 {
			return false
		}
	}
	return true
}
func KILMT04Time(t time.Time) bool {
	return !t.IsZero() && t.Location() == time.UTC && t.Year() >= 1 && t.Year() <= 9999 && time.Unix(t.Unix(), int64(t.Nanosecond())).UTC().Equal(t)
}
func KILMT04TypeOK(t KILMT04Type) bool {
	if t.Kind == "bool" {
		return t.Unit == [3]int8{}
	}
	if t.Kind != "number" {
		return false
	}
	for _, v := range t.Unit {
		if v < -8 || v > 8 {
			return false
		}
	}
	return true
}
func KILMT04CopyReceipt(r KILMT04Receipt) KILMT04Receipt {
	r.Nodes = append([]KILMT04DagNode(nil), r.Nodes...)
	for i := range r.Nodes {
		n := &r.Nodes[i]
		n.Srcs = append([]int(nil), n.Srcs...)
		if n.Feature != nil {
			f := *n.Feature
			n.Feature = &f
		}
	}
	return r
}
func (d *KILMT04Dag) KILMT04Receipt() KILMT04Receipt { return KILMT04CopyReceipt(d.receipt) }
func (d *KILMT04Dag) KILMT04Digest() string          { return d.digest }

// This is structural lowering, not evaluation: numeric result arithmetic and
// domain checks remain the evaluator's responsibility. No float reordering,
// folding or deduplication; shared edges point to exactly the same definition.
func KILMT04LowerRegisterProgram(p KILMT04RegisterProgram) (*KILMT04Dag, error) {
	if p.MaxNodes < 1 || p.MaxNodes > KILMT04MaxNodes || p.MaxEdges < 1 || p.MaxEdges > KILMT04MaxEdges || p.MaxWarmup < 1 || p.MaxWarmup > KILMT04MaxWarmup ||
		len(p.Instructions) == 0 || len(p.Instructions) > p.MaxNodes || len(p.Features) > p.MaxNodes || !KILMT04Time(p.Cutoff) {
		return nil, KILMT04Invalid
	}
	features := make(map[string]KILMT04Feature, len(p.Features))
	for _, f := range p.Features {
		if !KILMT04Text(f.ID) || !KILMT04Text(f.Schema) || !KILMT04Text(f.Version) || !KILMT04TypeOK(f.Type) || !KILMT04Time(f.EventAt) || !KILMT04Time(f.AvailableAt) || f.AvailableAt.Before(f.EventAt) || f.AvailableBars < 0 || f.AvailableBars > KILMT04MaxWarmup {
			return nil, KILMT04Invalid
		}
		if _, ok := features[f.ID]; ok {
			return nil, KILMT04Invalid
		}
		features[f.ID] = f
	}
	defs := make(map[string]int)
	nodes := make([]KILMT04DagNode, 0, len(p.Instructions))
	edges := 0
	for i, ins := range p.Instructions {
		if !KILMT04Text(ins.Dest) || ins.OpVersion != 1 || !KILMT04TypeOK(ins.Type) || len(ins.Srcs) > 2 || len(ins.Srcs) > p.MaxEdges-edges {
			return nil, KILMT04Invalid
		}
		edges += len(ins.Srcs)
		n := KILMT04DagNode{Definition: KILMT04Ref{ins.Dest, i + 1}, Op: ins.Op, OpVersion: ins.OpVersion, Type: ins.Type, LiteralBits: ins.LiteralBits, Window: ins.Window, Warmup: 1}
		for _, src := range ins.Srcs {
			if !KILMT04Text(src.Register) {
				return nil, KILMT04Invalid
			}
			ix, ok := defs[src.Register]
			if !ok || src.Version != ix+1 {
				return nil, KILMT04Invalid
			}
			n.Srcs = append(n.Srcs, ix)
			if nodes[ix].Warmup > n.Warmup {
				n.Warmup = nodes[ix].Warmup
			}
		}
		noFeature := ins.FeatureID == "" && ins.FeatureSchema == "" && ins.FeatureVersion == ""
		switch ins.Op {
		case "const":
			if len(n.Srcs) != 0 || !noFeature || ins.Window != 0 {
				return nil, KILMT04Invalid
			}
			value := math.Float64frombits(ins.LiteralBits)
			if (ins.Type.Kind == "number" && (math.IsNaN(value) || math.IsInf(value, 0))) || (ins.Type.Kind == "bool" && ins.LiteralBits > 1) {
				return nil, KILMT04Invalid
			}
		case "feature":
			if len(n.Srcs) != 0 || ins.LiteralBits != 0 || ins.Window != 0 || !KILMT04Text(ins.FeatureID) || !KILMT04Text(ins.FeatureSchema) || !KILMT04Text(ins.FeatureVersion) {
				return nil, KILMT04Invalid
			}
			f, ok := features[ins.FeatureID]
			if !ok {
				return nil, KILMT04Unknown
			}
			if f.Schema != ins.FeatureSchema || f.Version != ins.FeatureVersion || f.Type != ins.Type {
				return nil, KILMT04Invalid
			}
			if f.AvailableAt.After(p.Cutoff) || f.AvailableBars == 0 {
				return nil, KILMT04Unknown
			}
			n.Feature = &f
		case "copy", "lag", "mean":
			if !noFeature || ins.LiteralBits != 0 || len(n.Srcs) != 1 || nodes[n.Srcs[0]].Type != ins.Type {
				return nil, KILMT04Invalid
			}
			if ins.Op == "copy" {
				if ins.Window != 0 {
					return nil, KILMT04Invalid
				}
			} else {
				if ins.Window < 1 || ins.Window > p.MaxWarmup || ins.Type.Kind != "number" {
					return nil, KILMT04Invalid
				}
				extra := ins.Window
				if ins.Op == "mean" {
					extra--
				}
				if extra > p.MaxWarmup-n.Warmup {
					return nil, KILMT04Invalid
				}
				n.Warmup += extra
			}
		case "add", "sub", "mul", "div", "lt", "gt", "eq":
			if !noFeature || ins.LiteralBits != 0 || ins.Window != 0 || len(n.Srcs) != 2 {
				return nil, KILMT04Invalid
			}
			a, b := nodes[n.Srcs[0]].Type, nodes[n.Srcs[1]].Type
			if a.Kind != "number" || b.Kind != "number" {
				return nil, KILMT04Invalid
			}
			out := a
			switch ins.Op {
			case "mul", "div":
				sign := 1
				if ins.Op == "div" {
					sign = -1
				}
				for j := range out.Unit {
					e := int(a.Unit[j]) + sign*int(b.Unit[j])
					if e < -8 || e > 8 {
						return nil, KILMT04Invalid
					}
					out.Unit[j] = int8(e)
				}
			default:
				if a != b {
					return nil, KILMT04Invalid
				}
				if ins.Op == "lt" || ins.Op == "gt" || ins.Op == "eq" {
					out = KILMT04Type{Kind: "bool"}
				}
			}
			if out != ins.Type {
				return nil, KILMT04Invalid
			}
		default:
			return nil, KILMT04Invalid
		}
		nodes = append(nodes, n)
		defs[ins.Dest] = i
	}
	if !KILMT04Text(p.Output.Register) {
		return nil, KILMT04Invalid
	}
	output, ok := defs[p.Output.Register]
	if !ok || p.Output.Version != output+1 {
		return nil, KILMT04Invalid
	}
	// Propagate required observation history backward along only reachable edges.
	// Unused instructions remain in the receipt, marked unreachable; default
	// policy rejects any orphan. No cloning of subtrees or exponential expansion.
	need := make([]int, len(nodes))
	need[output] = 1
	for i := len(nodes) - 1; i >= 0; i-- {
		n := &nodes[i]
		if need[i] == 0 {
			if !p.AllowOrphans {
				return nil, KILMT04Invalid
			}
			continue
		}
		n.Reachable = true
		if n.Feature != nil && n.Feature.AvailableBars < need[i] {
			return nil, KILMT04Unknown
		}
		amount := need[i]
		if n.Op == "lag" {
			amount += n.Window
		}
		if n.Op == "mean" {
			amount += n.Window - 1
		}
		if amount > p.MaxWarmup {
			return nil, KILMT04Invalid
		}
		for _, src := range n.Srcs {
			if need[src] < amount {
				need[src] = amount
			}
		}
	}
	r := KILMT04Receipt{Schema: "KILMT04/v1", Cutoff: p.Cutoff, Output: output, OutputDefinition: p.Output, AllowOrphans: p.AllowOrphans, MaxNodes: p.MaxNodes, MaxEdges: p.MaxEdges, MaxWarmup: p.MaxWarmup, Nodes: nodes}
	serialized, err := json.Marshal(r)
	if err != nil {
		return nil, KILMT04Invalid
	}
	h := sha256.Sum256(serialized)
	return &KILMT04Dag{receipt: r, digest: hex.EncodeToString(h[:])}, nil
}
