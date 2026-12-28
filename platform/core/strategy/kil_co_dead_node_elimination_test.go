package strategy

import (
	"crypto/sha256"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func kILCO01V(s string, v uint64) KILCO01ValueID { return KILCO01ValueID{s, v} }
func kILCO01N(id, kind string, def KILCO01ValueID, uses ...KILCO01ValueID) KILCO01Node {
	return KILCO01Node{id, kind, "VALID", fmt.Sprintf("%x", sha256.Sum256([]byte("instruction"+id))), fmt.Sprintf("%x", sha256.Sum256([]byte("proof"+id))), "", def, uses}
}
func kILCO01Fixture() KILCO01Plan {
	a := kILCO01V("input", 1)
	b := kILCO01V("r", 1)
	c := kILCO01V("r", 2)
	d := kILCO01V("root", 1)
	p := KILCO01Plan{"SYNTHETIC_OFFLINE", "fixture", "UNUSED_TOTAL_NOT_EVALUATED", []KILCO01ValueID{a}, []KILCO01Node{
		kILCO01N("a", "PURE_TOTAL", b, a), kILCO01N("overwrite", "PURE_TOTAL", c, b), kILCO01N("root", "PURE_TOTAL", d, b, c), kILCO01N("dead", "PURE_TOTAL", kILCO01V("dead", 1), c),
		kILCO01N("guard-dep", "PURE_TOTAL", kILCO01V("dep", 1), a), kILCO01N("guard", "REQUIRED_GUARD", kILCO01V("guard", 1), kILCO01V("dep", 1)), kILCO01N("maybe-error", "PURE_MAY_ERROR", kILCO01V("error", 1), a),
	}, []KILCO01Root{{"output", "OUTPUT", d}, {"proof", "EVIDENCE", b}, {"input", "DIAGNOSTIC", a}}}
	kILCO01Bind(&p)
	return p
}
func TestKILCO01RootsAndRequiredSemantics(t *testing.T) {
	p := kILCO01Fixture()
	before := kILCO01Fixture()
	r, e := KILCO01Eliminate(p)
	if e != nil || r.ActualVerified || r.OriginalCount != 7 || r.KeptCount != 6 || !reflect.DeepEqual(r.RemovedIDs, []string{"dead"}) || r.Roots[0].KeptIndex != 2 || r.Roots[1].KeptIndex != 0 || r.Roots[2].KeptIndex != -1 || r.Kept[3].ID != "guard-dep" || r.Kept[4].ID != "guard" || r.Kept[5].ID != "maybe-error" || !reflect.DeepEqual(before, p) {
		t.Fatal(r, e)
	}
	r.Kept[0].Uses[0].Register = "mutated"
	if !reflect.DeepEqual(before, p) {
		t.Fatal("alias")
	}
	p.RuntimePolicy = "PRESERVE_ALL_EVALUATION"
	kILCO01Bind(&p)
	r, e = KILCO01Eliminate(p)
	if e != nil || r.KeptCount != 7 || r.RemovedCount != 0 {
		t.Fatal(r, e)
	}
}
func TestKILCO01RejectWholeGraphBeforeDCE(t *testing.T) {
	for _, mut := range []func(*KILCO01Plan){
		func(p *KILCO01Plan) { p.Nodes[3].StaticStatus = "INVALID" },
		func(p *KILCO01Plan) { p.Nodes[3].StaticProofSHA = "" },
		func(p *KILCO01Plan) { p.Nodes[3].Uses = []KILCO01ValueID{kILCO01V("missing", 1)} },
		func(p *KILCO01Plan) { p.Nodes[3].Uses = []KILCO01ValueID{p.Nodes[3].Defines} },
		func(p *KILCO01Plan) { p.Nodes[3].Uses = []KILCO01ValueID{p.Nodes[5].Defines} },
		func(p *KILCO01Plan) { p.Nodes[3].Kind = "UNKNOWN_EFFECT" },
		func(p *KILCO01Plan) { p.Nodes[3].Defines = p.Nodes[0].Defines },
		func(p *KILCO01Plan) { p.Nodes[3].Uses = []KILCO01ValueID{kILCO01V(strings.Repeat("x", 129), 1)} },
		func(p *KILCO01Plan) { p.Roots[0].Value.Register = strings.Repeat("x", 129) },
		func(p *KILCO01Plan) { p.RuntimePolicy = "UNKNOWN" },
		func(p *KILCO01Plan) { p.Nodes = make([]KILCO01Node, KILCO01MaxNodes+1) },
	} {
		p := kILCO01Fixture()
		mut(&p)
		kILCO01Bind(&p)
		if r, e := KILCO01Eliminate(p); e == nil || r.Kept != nil {
			t.Fatal(r, e)
		}
	}
}
func TestKILCO01IndependentReachabilityReference(t *testing.T) {
	// Independent recursive closure on compact DAG cells. All valid nodes.
	for mask := 1; mask < 16; mask++ {
		p := KILCO01Plan{Scope: "SYNTHETIC_OFFLINE", PlanID: "oracle", RuntimePolicy: "UNUSED_TOTAL_NOT_EVALUATED"}
		parents := [][]int{{}, {0}, {0}, {1, 2}}
		for j, pp := range parents {
			u := []KILCO01ValueID{}
			for _, x := range pp {
				u = append(u, kILCO01V(fmt.Sprint(x), 1))
			}
			p.Nodes = append(p.Nodes, kILCO01N(fmt.Sprint(j), "PURE_TOTAL", kILCO01V(fmt.Sprint(j), 1), u...))
		}
		want := map[int]bool{}
		var visit func(int)
		visit = func(j int) {
			if want[j] {
				return
			}
			want[j] = true
			for _, d := range parents[j] {
				visit(d)
			}
		}
		for j := 0; j < 4; j++ {
			if mask&(1<<j) != 0 {
				p.Roots = append(p.Roots, KILCO01Root{fmt.Sprint(j), "OUTPUT", kILCO01V(fmt.Sprint(j), 1)})
				visit(j)
			}
		}
		kILCO01Bind(&p)
		r, e := KILCO01Eliminate(p)
		if e != nil || r.KeptCount != len(want) {
			t.Fatal(mask, r, e)
		}
		for j, n := range p.Nodes {
			found := false
			for _, k := range r.Kept {
				found = found || k.ID == n.ID
			}
			if found != want[j] {
				t.Fatal(mask, r)
			}
		}
	}
}

func TestKILCO01StaticReceiptCannotRebind(t *testing.T) {
	p := kILCO01Fixture()
	p.Nodes[3].InstructionSHA = fmt.Sprintf("%x", sha256.Sum256([]byte("replacement")))
	if q, e := KILCO01Eliminate(p); e == nil || q.Kept != nil {
		t.Fatal(q, e)
	}
}

func kILCO01Bind(p *KILCO01Plan) {
	graph := KILCO01GraphDigest(*p)
	for j := range p.Nodes {
		p.Nodes[j].StaticReceiptSHA = KILCO01StaticDigest(graph, p.Nodes[j])
	}
}
func TestKILCO01DownstreamReceiptBindsUpstream(t *testing.T) {
	p := kILCO01Fixture()
	initial := KILCO01GraphDigest(p)
	p.Nodes[0].InstructionSHA = fmt.Sprintf("%x", sha256.Sum256([]byte("changed-denominator")))
	next := KILCO01GraphDigest(p)
	if initial == next || next == "" {
		t.Fatal(initial, next)
	}
	p.Nodes[0].StaticReceiptSHA = KILCO01StaticDigest(next, p.Nodes[0])
	if q, e := KILCO01Eliminate(p); e == nil || q.Kept != nil {
		t.Fatal("downstream stale proof accepted", q)
	}
	// Receipt digest exclusion: rebinding all is structurally coherent, not proof authentication.
	kILCO01Bind(&p)
	if q, e := KILCO01Eliminate(p); e != nil || q.GraphSHA != next || q.ActualVerified {
		t.Fatal(q, e)
	}
}
func TestKILCO01GraphDigestCoversAllAndExcludesReceipts(t *testing.T) {
	original := kILCO01Fixture()
	base := KILCO01GraphDigest(original)
	for _, mut := range []func(*KILCO01Plan){
		func(p *KILCO01Plan) { p.RuntimePolicy = "PRESERVE_ALL_EVALUATION" },
		func(p *KILCO01Plan) { p.Roots[0], p.Roots[1] = p.Roots[1], p.Roots[0] },
		func(p *KILCO01Plan) { p.Nodes[2].Uses[0], p.Nodes[2].Uses[1] = p.Nodes[2].Uses[1], p.Nodes[2].Uses[0] },
		func(p *KILCO01Plan) {
			p.Nodes[0].StaticProofSHA = fmt.Sprintf("%x", sha256.Sum256([]byte("different-proof")))
		},
		func(p *KILCO01Plan) { p.Inputs[0].Version++ },
	} {
		p := kILCO01Fixture()
		mut(&p)
		if h := KILCO01GraphDigest(p); h == "" || h == base {
			t.Fatal(h, base)
		}
	}
	p := kILCO01Fixture()
	p.Nodes[0].StaticReceiptSHA = ""
	if KILCO01GraphDigest(p) != base {
		t.Fatal("receipt included")
	}
	p = kILCO01Fixture()
	p.Nodes[0].ID = string([]byte{0xff})
	if KILCO01GraphDigest(p) != "" {
		t.Fatal("invalid UTF8")
	}
}
