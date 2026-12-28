package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
)

const KILCO01MaxNodes = 4096
const KILCO01MaxInputs = 4096
const KILCO01MaxUses = 65536

type KILCO01ValueID struct {
	Register string
	Version  uint64
}
type KILCO01Node struct {
	ID, Kind, StaticStatus, InstructionSHA, StaticProofSHA, StaticReceiptSHA string
	Defines                                                                  KILCO01ValueID
	Uses                                                                     []KILCO01ValueID
}
type KILCO01Root struct {
	ID, Kind string
	Value    KILCO01ValueID
}
type KILCO01Plan struct {
	Scope, PlanID, RuntimePolicy string
	Inputs                       []KILCO01ValueID
	Nodes                        []KILCO01Node
	Roots                        []KILCO01Root
}
type KILCO01RootMapping struct {
	Root                     KILCO01Root
	OriginalIndex, KeptIndex int
}
type KILCO01Report struct {
	PlanID, Status, RuntimePolicy          string
	OriginalCount, KeptCount, RemovedCount int
	Kept                                   []KILCO01Node
	RemovedIDs                             []string
	Roots                                  []KILCO01RootMapping
	ActualVerified                         bool
}

func kILCO01ID(s string) bool {
	return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s && !strings.ContainsAny(s, "\x00\t\r\n")
}
func kILCO01Value(v KILCO01ValueID) bool { return kILCO01ID(v.Register) && v.Version > 0 }
func kILCO01SHA(s string) bool {
	if len(s) != 64 || s == "0000000000000000000000000000000000000000000000000000000000000000" {
		return false
	}
	b, e := hex.DecodeString(s)
	return e == nil && hex.EncodeToString(b) == s
}
func kILCO01Kind(s string) bool {
	switch s {
	case "PURE_TOTAL", "PURE_MAY_ERROR", "REQUIRED_GUARD", "REQUIRED_EVIDENCE", "REQUIRED_DIAGNOSTIC":
		return true
	}
	return false
}

// Canonical structural binding of caller-declared static proof to the
// exact instruction identity, SSA edges, and plan ID. It is not a proof verifier.
func KILCO01StaticDigest(plan string, n KILCO01Node) string {
	if !kILCO01ID(plan) || !kILCO01ID(n.ID) || !kILCO01Kind(n.Kind) || n.StaticStatus != "VALID" || !kILCO01SHA(n.InstructionSHA) || !kILCO01SHA(n.StaticProofSHA) || !kILCO01Value(n.Defines) || len(n.Uses) > KILCO01MaxUses {
		return ""
	}
	if n.StaticReceiptSHA != "" && !kILCO01SHA(n.StaticReceiptSHA) {
		return ""
	}
	for _, v := range n.Uses {
		if !kILCO01Value(v) {
			return ""
		}
	}
	n.StaticReceiptSHA = ""
	b, e := json.Marshal(struct {
		Plan string
		Node KILCO01Node
	}{plan, n})
	if e != nil {
		return ""
	}
	h := sha256.Sum256(append([]byte("KILCO01-static-receipt-v1\x00"), b...))
	return hex.EncodeToString(h[:])
}

// KILCO01Eliminate validates the COMPLETE frozen declaration before walking
// roots (including unreachable nodes). StaticStatus/ProofSHA are caller
// asserted validation metadata; this pass cannot prove expression typing,
// purity or totality. It rejects unverified/invalid declarations and unknown
// effects rather than treating DCE as static validation. Only PURE_TOTAL
// may be removed under the explicitly declared unused-evaluation policy.
// Potential failures, required guard/evidence/diagnostic and their deps
// remain roots. No runtime, evaluation, allocation or performance claim.
func KILCO01Eliminate(p KILCO01Plan) (KILCO01Report, error) {
	bad := func() (KILCO01Report, error) {
		return KILCO01Report{}, errors.New("invalid or unverified KILCO01 frozen SSA declaration")
	}
	if p.Scope != "SYNTHETIC_OFFLINE" || !kILCO01ID(p.PlanID) || (p.RuntimePolicy != "UNUSED_TOTAL_NOT_EVALUATED" && p.RuntimePolicy != "PRESERVE_ALL_EVALUATION") || len(p.Nodes) < 1 || len(p.Nodes) > KILCO01MaxNodes || len(p.Inputs) > KILCO01MaxInputs || len(p.Roots) < 1 || len(p.Roots) > KILCO01MaxUses {
		return bad()
	}
	uses := len(p.Roots)
	for _, n := range p.Nodes {
		if len(n.Uses) > KILCO01MaxUses-uses {
			return bad()
		}
		uses += len(n.Uses)
	}
	defs := map[KILCO01ValueID]int{}
	lastVersion := map[string]uint64{}
	define := func(v KILCO01ValueID, i int) bool {
		if !kILCO01Value(v) || v.Version <= lastVersion[v.Register] {
			return false
		}
		if _, ok := defs[v]; ok {
			return false
		}
		defs[v] = i
		lastVersion[v.Register] = v.Version
		return true
	}
	for _, v := range p.Inputs {
		if !define(v, -1) {
			return bad()
		}
	}
	seen := map[string]bool{}
	for j, n := range p.Nodes {
		if !kILCO01ID(n.ID) || seen[n.ID] || !kILCO01Kind(n.Kind) || n.StaticStatus != "VALID" || !kILCO01SHA(n.StaticReceiptSHA) || n.StaticReceiptSHA != KILCO01StaticDigest(p.PlanID, n) {
			return bad()
		}
		seen[n.ID] = true
		for _, u := range n.Uses {
			if !kILCO01Value(u) {
				return bad()
			}
			if _, ok := defs[u]; !ok {
				return bad()
			}
		}
		if !define(n.Defines, j) {
			return bad()
		}
	}
	live := make([]bool, len(p.Nodes))
	roots := make([]KILCO01RootMapping, 0, len(p.Roots))
	seenRoot := map[string]bool{}
	for _, r := range p.Roots {
		if !kILCO01ID(r.ID) || seenRoot[r.ID] || !kILCO01Value(r.Value) || (r.Kind != "OUTPUT" && r.Kind != "EVIDENCE" && r.Kind != "DIAGNOSTIC") {
			return bad()
		}
		seenRoot[r.ID] = true
		j, ok := defs[r.Value]
		if !ok {
			return bad()
		}
		if j >= 0 {
			live[j] = true
		}
		roots = append(roots, KILCO01RootMapping{Root: r, OriginalIndex: j, KeptIndex: -1})
	}
	for j, n := range p.Nodes {
		if p.RuntimePolicy == "PRESERVE_ALL_EVALUATION" || n.Kind != "PURE_TOTAL" {
			live[j] = true
		}
	}
	// Reverse topo pass: all dependencies precede definitions, including reads
	// of an old register version in an instruction that defines a newer one.
	for j := len(p.Nodes) - 1; j >= 0; j-- {
		if live[j] {
			for _, u := range p.Nodes[j].Uses {
				d := defs[u]
				if d >= 0 {
					live[d] = true
				}
			}
		}
	}
	out := KILCO01Report{PlanID: p.PlanID, Status: "SYNTHETIC_DCE_PLAN_ONLY", RuntimePolicy: p.RuntimePolicy, OriginalCount: len(p.Nodes), Roots: roots}
	remap := make([]int, len(p.Nodes))
	for j, n := range p.Nodes {
		if live[j] {
			remap[j] = len(out.Kept)
			n.Uses = append([]KILCO01ValueID(nil), n.Uses...)
			out.Kept = append(out.Kept, n)
		} else {
			remap[j] = -1
			out.RemovedIDs = append(out.RemovedIDs, n.ID)
		}
	}
	for j := range out.Roots {
		r := &out.Roots[j]
		if r.OriginalIndex >= 0 {
			r.KeptIndex = remap[r.OriginalIndex]
		}
	}
	out.KeptCount = len(out.Kept)
	out.RemovedCount = len(out.RemovedIDs)
	return out, nil
}
