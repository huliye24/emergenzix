package strategy

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func KILNE04Fixture() KILNE04Graph {
	return KILNE04Graph{Schema: KILNE04Schema, Nodes: []KILNE04Node{{"i", "input", "f", "FLOAT64", "DIMENSIONLESS", "none"}, {"h1", "hidden", "", "FLOAT64", "DIMENSIONLESS", "linear"}, {"h2", "hidden", "", "FLOAT64", "DIMENSIONLESS", "relu"}, {"o", "output", "", "FLOAT64", "DIMENSIONLESS", "linear"}}, Edges: []KILNE04Edge{{"e1", "i", "h1"}, {"e2", "h1", "h2"}, {"e3", "h2", "o"}}, RequiredOutputs: []string{"o"}}
}
func KILNE04FixtureRequest(g KILNE04Graph, kind string) KILNE04Request {
	sha, e := KILNE04TopologySHA(g)
	if e != nil {
		panic(e)
	}
	return KILNE04Request{"SYNTHETIC_OFFLINE", strings.Repeat("a", 64), sha, kind, 42, g}
}
func TestKILNE04SplitAndReproducibility(t *testing.T) {
	g := KILNE04Fixture()
	p := KILNE04FixtureRequest(g, "SPLIT_EDGE")
	before := kilNE04Copy(g)
	r, e := KILNE04Propose(p)
	if e != nil || r.Status != "EDIT_PROPOSED_NOT_EVIDENCE" || r.InheritedEvidence || len(r.Child.Nodes) != 5 || len(r.Child.Edges) != 4 || r.ChildTopologySHA == p.ExpectedTopologySHA || len(r.InnovationID) != 64 || !reflect.DeepEqual(before, g) {
		t.Fatal(r, e)
	}
	if kilNE04IO(r.Child) != kilNE04IO(g) {
		t.Fatal("IO changed")
	}
	for _, x := range r.Child.Edges {
		if x.ID == r.Operation.TargetID {
			t.Fatal("old split edge retained")
		}
	}
	for k := 0; k < 32; k++ {
		q := p
		q.Graph = kilNE04Copy(g)
		q.Graph.Nodes[k%4], q.Graph.Nodes[(k+1)%4] = q.Graph.Nodes[(k+1)%4], q.Graph.Nodes[k%4]
		q.Graph.Edges[k%3], q.Graph.Edges[(k+1)%3] = q.Graph.Edges[(k+1)%3], q.Graph.Edges[k%3]
		z, e := KILNE04Propose(q)
		if e != nil || !reflect.DeepEqual(r, z) {
			t.Fatal(z, e)
		}
	}
	r.Child.Nodes[0].ID = "changed"
	if g.Nodes[0].ID != "i" {
		t.Fatal("alias")
	}
}
func TestKILNE04CycleAndRemovalConstraints(t *testing.T) {
	g := KILNE04Fixture()
	canon, _ := kilNE04Canonical(g)
	p := KILNE04FixtureRequest(g, "ADD_EDGE")
	op := KILNE04Operation{Kind: "ADD_EDGE", From: "h2", To: "h1"}
	if child, ok := kilNE04Apply(canon, op, kilNE04Innovation(p.ParentGenomeSHA, p.ExpectedTopologySHA, op)); ok || len(child.Nodes) > 0 {
		t.Fatal(child)
	}
	for _, k := range []string{"REMOVE_HIDDEN", "REMOVE_EDGE"} {
		p := KILNE04FixtureRequest(g, k)
		r, e := KILNE04Propose(p)
		if e != nil || r.Status != "UNKNOWN_NO_COMPATIBLE_EDIT" || len(r.Child.Nodes) != 0 || r.Rejected == 0 {
			t.Fatal(r, e)
		}
	}
	p = KILNE04FixtureRequest(g, "REPLACE_ACTIVATION")
	r, e := KILNE04Propose(p)
	if e != nil || r.Status != "EDIT_PROPOSED_NOT_EVIDENCE" || kilNE04IO(r.Child) != kilNE04IO(canon) {
		t.Fatal(r, e)
	}
}
func TestKILNE04AddAndRemoveHidden(t *testing.T) {
	g := KILNE04Graph{Schema: KILNE04Schema, Nodes: []KILNE04Node{{"i", "input", "f", "FLOAT64", "DIMENSIONLESS", "none"}, {"o", "output", "", "FLOAT64", "DIMENSIONLESS", "linear"}}, Edges: []KILNE04Edge{{"e", "i", "o"}}, RequiredOutputs: []string{"o"}}
	p := KILNE04FixtureRequest(g, "ADD_HIDDEN")
	r, e := KILNE04Propose(p)
	if e != nil || r.Status != "EDIT_PROPOSED_NOT_EVIDENCE" || len(r.Child.Nodes) != 3 || len(r.Child.Edges) != 3 {
		t.Fatal(r, e)
	}
	p = KILNE04FixtureRequest(r.Child, "REMOVE_HIDDEN")
	q, e := KILNE04Propose(p)
	sha, _ := KILNE04TopologySHA(g)
	if e != nil || q.Status != "EDIT_PROPOSED_NOT_EVIDENCE" || q.ChildTopologySHA != sha {
		t.Fatal(q, e)
	}
}
func TestKILNE04FullBoundsAndInvalid(t *testing.T) {
	g := KILNE04Graph{Schema: KILNE04Schema}
	for i := 0; i < 64; i++ {
		id := fmt.Sprintf("n%d", i)
		v := KILNE04Node{id, "hidden", "", "FLOAT64", "DIMENSIONLESS", "linear"}
		if i == 0 {
			v.Role = "input"
			v.FeatureID = "f"
			v.Activation = "none"
		}
		if i == 63 {
			v.Role = "output"
			g.RequiredOutputs = []string{id}
		}
		g.Nodes = append(g.Nodes, v)
		if i > 0 {
			g.Edges = append(g.Edges, KILNE04Edge{fmt.Sprintf("e%d", i), fmt.Sprintf("n%d", i-1), id})
		}
	}
	p := KILNE04FixtureRequest(g, "SPLIT_EDGE")
	r, e := KILNE04Propose(p)
	if e != nil || r.Status != "UNKNOWN_NO_COMPATIBLE_EDIT" || r.Candidates != 0 {
		t.Fatal(r, e)
	}
	g.Nodes = append(g.Nodes, g.Nodes[0])
	if _, e := KILNE04TopologySHA(g); e == nil {
		t.Fatal("node cap")
	}
	g = KILNE04Graph{Schema: KILNE04Schema}
	for i := 0; i < 16; i++ {
		a, b := fmt.Sprintf("i%d", i), fmt.Sprintf("o%d", i)
		g.Nodes = append(g.Nodes, KILNE04Node{a, "input", fmt.Sprintf("f%d", i), "FLOAT64", "PRICE", "none"}, KILNE04Node{b, "output", "", "FLOAT64", "PRICE", "linear"})
		g.RequiredOutputs = append(g.RequiredOutputs, b)
		for j := 0; j < 16; j++ {
			g.Edges = append(g.Edges, KILNE04Edge{fmt.Sprintf("e%d_%d", i, j), a, fmt.Sprintf("o%d", j)})
		}
	}
	p = KILNE04FixtureRequest(g, "SPLIT_EDGE")
	r, e = KILNE04Propose(p)
	if e != nil || r.Candidates != 0 || r.Status != "UNKNOWN_NO_COMPATIBLE_EDIT" {
		t.Fatal(r, e)
	}
	g.Edges = append(g.Edges, g.Edges[0])
	if _, e := KILNE04TopologySHA(g); e == nil {
		t.Fatal("edge cap")
	}
	p = KILNE04FixtureRequest(KILNE04Fixture(), "ANY")
	p.ExpectedTopologySHA = strings.Repeat("f", 64)
	if r, e := KILNE04Propose(p); e == nil || r.Status != "INVALID" {
		t.Fatal(r, e)
	}
}
