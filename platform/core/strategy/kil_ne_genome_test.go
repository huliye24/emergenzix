package strategy

import (
	"math"
	"reflect"
	"strings"
	"testing"
)

func KILNE01Fixture() KILNE01Spec {
	p := KILNE01Port{"FLOAT64", "DIMENSIONLESS"}
	return KILNE01Spec{SchemaVersion: KILNE01SchemaVersion, Nodes: []KILNE01Node{{"i1", KILNE01Input, "f1", p, KILNE01None, 0}, {"i2", KILNE01Input, "f2", p, KILNE01None, 0}, {"h", KILNE01Hidden, "", p, KILNE01Tanh, .1}, {"o", KILNE01Output, "", p, KILNE01Linear, 0}}, Edges: []KILNE01Edge{{"e1", "i1", "h", .5}, {"e2", "i2", "h", -.3}, {"e3", "h", "o", 1}}, RequiredOutputs: []string{"o"}}
}
func TestKILNE01CanonicalPermutationsAndCopies(t *testing.T) {
	s := KILNE01Fixture()
	before := KILNE01Copy(s)
	g, e := KILNE01Compile(s)
	if e != nil || len(g.KILNE01SHA()) != 64 || g.KILNE01InheritsEvidence() || !reflect.DeepEqual(g.KILNE01TopologicalOrder(), []string{"i1", "i2", "h", "o"}) || !reflect.DeepEqual(before, s) {
		t.Fatal(g, e)
	}
	for i := 0; i < 32; i++ {
		q := KILNE01Copy(s)
		q.Nodes[i%4], q.Nodes[(i+1)%4] = q.Nodes[(i+1)%4], q.Nodes[i%4]
		q.Edges[i%3], q.Edges[(i+1)%3] = q.Edges[(i+1)%3], q.Edges[i%3]
		h, e := KILNE01Compile(q)
		if e != nil || h.KILNE01SHA() != g.KILNE01SHA() || !reflect.DeepEqual(h.KILNE01TopologicalOrder(), g.KILNE01TopologicalOrder()) {
			t.Fatal(h, e)
		}
	}
	s.Nodes[0].FeatureID = "changed"
	s.Edges[0].Weight = 9
	snap := g.KILNE01Snapshot()
	snap.Nodes[0].ID = "changed"
	snap.Edges[0].Weight = 9
	order := g.KILNE01TopologicalOrder()
	order[0] = "changed"
	if g.KILNE01Snapshot().Nodes[0].ID == "changed" || g.KILNE01Snapshot().Edges[0].Weight == 9 || g.KILNE01TopologicalOrder()[0] == "changed" {
		t.Fatal("mutable alias")
	}
}
func TestKILNE01ExactHashAndLineage(t *testing.T) {
	s := KILNE01Fixture()
	g, e := KILNE01Compile(s)
	if e != nil {
		t.Fatal(e)
	}
	s.Edges[2].Weight = math.Nextafter(1, 2)
	h, e := KILNE01Compile(s)
	if e != nil || h.KILNE01SHA() == g.KILNE01SHA() {
		t.Fatal(h, e)
	}
	s = KILNE01Fixture()
	s.Generation = 1
	s.Parents = []KILNE01Parent{{g.KILNE01SHA(), 0}}
	h, e = KILNE01Compile(s)
	if e != nil || h.KILNE01SHA() == g.KILNE01SHA() || h.KILNE01InheritsEvidence() {
		t.Fatal(h, e)
	}
	s.Parents[0].GenomeSHA = strings.Repeat("a", 64)
	q, e := KILNE01Compile(s)
	if e != nil || q.KILNE01SHA() == h.KILNE01SHA() {
		t.Fatal(q, e)
	}
	s.Parents = append(s.Parents, KILNE01Parent{strings.Repeat("b", 64), 0})
	a, e := KILNE01Compile(s)
	if e != nil {
		t.Fatal(e)
	}
	s.Parents[0], s.Parents[1] = s.Parents[1], s.Parents[0]
	b, e := KILNE01Compile(s)
	if e != nil || a.KILNE01SHA() != b.KILNE01SHA() {
		t.Fatal(b, e)
	}
}
func TestKILNE01InvalidGraphAndLineage(t *testing.T) {
	for _, f := range []func(*KILNE01Spec){
		func(s *KILNE01Spec) { s.SchemaVersion = "other" },
		func(s *KILNE01Spec) { s.Generation = 1 },
		func(s *KILNE01Spec) { s.Generation = 1; s.Parents = []KILNE01Parent{{"forged", 0}} },
		func(s *KILNE01Spec) { s.Generation = 1; s.Parents = []KILNE01Parent{{strings.Repeat("0", 64), 0}} },
		func(s *KILNE01Spec) { s.Generation = 1; s.Parents = []KILNE01Parent{{strings.Repeat("a", 64), 1}} },
		func(s *KILNE01Spec) { s.Generation = 3; s.Parents = []KILNE01Parent{{strings.Repeat("a", 64), 0}} },
		func(s *KILNE01Spec) {
			s.Generation = 1
			s.Parents = []KILNE01Parent{{strings.Repeat("a", 64), 0}, {strings.Repeat("a", 64), 0}}
		},
		func(s *KILNE01Spec) { s.Nodes[1].ID = s.Nodes[0].ID },
		func(s *KILNE01Spec) { s.Nodes[1].FeatureID = s.Nodes[0].FeatureID },
		func(s *KILNE01Spec) { s.Nodes[2].Activation = "sigmoid" },
		func(s *KILNE01Spec) { s.Nodes[2].Port.Unit = "PRICE" },
		func(s *KILNE01Spec) { s.Nodes[0].Port.Scalar = "BOOL" },
		func(s *KILNE01Spec) { s.Nodes[0].Bias = 1 },
		func(s *KILNE01Spec) { s.Nodes[2].FeatureID = "alias" },
		func(s *KILNE01Spec) { s.Edges[0].To = "absent" },
		func(s *KILNE01Spec) { s.Edges[1].ID = s.Edges[0].ID },
		func(s *KILNE01Spec) { s.Edges[1].From = s.Edges[0].From },
		func(s *KILNE01Spec) { s.Edges[0].Weight = math.Inf(1) },
		func(s *KILNE01Spec) { s.Edges[0].Weight = 11 },
		func(s *KILNE01Spec) { s.Nodes[2].Bias = math.NaN() },
		func(s *KILNE01Spec) { s.Edges = s.Edges[:2] },
		func(s *KILNE01Spec) { s.Edges = append(s.Edges, KILNE01Edge{"e4", "h", "i1", 1}) },
		func(s *KILNE01Spec) {
			p := s.Nodes[2].Port
			s.Nodes = append(s.Nodes, KILNE01Node{"h2", KILNE01Hidden, "", p, KILNE01Linear, 0})
			s.Edges = append(s.Edges, KILNE01Edge{"e4", "h", "h2", 1}, KILNE01Edge{"e5", "h2", "h", 1})
		},
		func(s *KILNE01Spec) { s.RequiredOutputs = []string{"h"} },
		func(s *KILNE01Spec) { s.Nodes = make([]KILNE01Node, KILNE01MaxNodes+1) },
		func(s *KILNE01Spec) { s.Edges = make([]KILNE01Edge, KILNE01MaxEdges+1) },
	} {
		s := KILNE01Fixture()
		f(&s)
		if g, e := KILNE01Compile(s); e == nil || g != nil {
			t.Fatal(g, e)
		}
	}
}
func TestKILNE01TypedLinearNonDimensionless(t *testing.T) {
	s := KILNE01Fixture()
	for i := range s.Nodes {
		s.Nodes[i].Port.Unit = "PRICE"
	}
	s.Nodes[2].Activation = KILNE01Linear
	if g, e := KILNE01Compile(s); e != nil || g.KILNE01SHA() == "" {
		t.Fatal(g, e)
	}
	s.Nodes[2].Activation = KILNE01Tanh
	if g, e := KILNE01Compile(s); e == nil || g != nil {
		t.Fatal(g, e)
	}
}
