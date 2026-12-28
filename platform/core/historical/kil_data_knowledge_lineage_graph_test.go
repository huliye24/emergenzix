package historical

import (
	"fmt"
	"reflect"
	"testing"
	"time"
)

func KILDA02FixtureAsset(id, kind, content string, parents ...KILDA02AssetID) *KILDA02Asset {
	return &KILDA02Asset{ID: KILDA02AssetID(id), LogicalID: id, Version: "v1", Type: kind, Hash: KILDA02HashContent(content), Schema: "fixture-v1", Partition: "SYNTHETIC", AvailableAt: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), ParentIDs: parents}
}
func KILDA02FixtureEdge(child *KILDA02Asset, parents ...*KILDA02Asset) *KILDA02Edge {
	e := &KILDA02Edge{Child: child.ID, Transformation: "fixture-transform", CodeSHA: KILDA02HashContent("code"), Config: KILDA02HashContent("config"), Schema: child.Schema, Cutoff: child.AvailableAt.Format(time.RFC3339Nano), OutputHash: child.Hash}
	for _, p := range parents {
		e.Parents = append(e.Parents, p.ID)
		e.InputHashes = append(e.InputHashes, p.Hash)
	}
	return e
}
func KILDA02MustAdd(t *testing.T, g *KILDA02Graph, assets ...*KILDA02Asset) {
	t.Helper()
	for _, a := range assets {
		if e := g.AddAsset(a); e != nil {
			t.Fatal(e)
		}
	}
}
func KILDA02MustEdge(t *testing.T, g *KILDA02Graph, e *KILDA02Edge) {
	t.Helper()
	if err := g.AddEdge(e); err != nil {
		t.Fatal(err)
	}
}
func TestKILDA02DiamondReuse(t *testing.T) {
	g := NewKILDA02Graph()
	a := KILDA02FixtureAsset("a", "raw", "A")
	b := KILDA02FixtureAsset("b", "raw", "B")
	c := KILDA02FixtureAsset("c", "cleaned", "C", a.ID)
	d := KILDA02FixtureAsset("d", "cleaned", "D", a.ID, b.ID)
	f := KILDA02FixtureAsset("f", "feature", "F", d.ID, c.ID)
	KILDA02MustAdd(t, g, f, d, c, b, a)
	KILDA02MustEdge(t, g, KILDA02FixtureEdge(f, d, c))
	KILDA02MustEdge(t, g, KILDA02FixtureEdge(d, b, a))
	KILDA02MustEdge(t, g, KILDA02FixtureEdge(c, a))
	if e := g.Validate(); e != nil {
		t.Fatal(e)
	}
	an, e := g.KILDA02Ancestors(f.ID)
	if e != nil || !reflect.DeepEqual(an, []KILDA02AssetID{"a", "b", "c", "d"}) {
		t.Fatal(an, e)
	}
	de, e := g.KILDA02Descendants(a.ID)
	if e != nil || !reflect.DeepEqual(de, []KILDA02AssetID{"c", "d", "f"}) {
		t.Fatal(de, e)
	}
	edges := g.SortedEdges()
	if len(edges) != 3 || edges[0].Child != "c" || edges[1].Child != "d" || edges[2].Child != "f" {
		t.Fatal(edges)
	}
}
func TestKILDA02MultipleVersions(t *testing.T) {
	g := NewKILDA02Graph()
	a := KILDA02FixtureAsset("raw1", "raw", "same")
	b := KILDA02FixtureAsset("raw2", "raw_revision", "same")
	b.LogicalID = a.LogicalID
	b.Version = "v2"
	c := KILDA02FixtureAsset("c", "feature", "C", a.ID, b.ID)
	KILDA02MustAdd(t, g, a, b, c)
	KILDA02MustEdge(t, g, KILDA02FixtureEdge(c, a, b))
	if e := g.Validate(); e != nil {
		t.Fatal(e)
	}
	x := *b
	x.Hash = KILDA02HashContent("different")
	if g.AddAsset(&x) == nil || g.Validate() == nil {
		t.Fatal("conflict failed closed")
	}
}
func TestKILDA02IncompleteHashAndParent(t *testing.T) {
	for _, mode := range []string{"nilhash", "extra", "wrong", "missing-parent", "partial", "no-edge", "wrong-output", "wrong-schema"} {
		t.Run(mode, func(t *testing.T) {
			g := NewKILDA02Graph()
			a := KILDA02FixtureAsset("a", "raw", "A")
			b := KILDA02FixtureAsset("b", "raw", "B")
			c := KILDA02FixtureAsset("c", "feature", "C", a.ID, b.ID)
			KILDA02MustAdd(t, g, a, c)
			if mode != "missing-parent" {
				KILDA02MustAdd(t, g, b)
			}
			e := KILDA02FixtureEdge(c, a, b)
			switch mode {
			case "nilhash":
				e.InputHashes = nil
			case "extra":
				e.InputHashes = append(e.InputHashes, a.Hash)
			case "wrong":
				e.InputHashes[0] = b.Hash
			case "partial":
				e = KILDA02FixtureEdge(c, a)
			case "wrong-output":
				e.OutputHash = a.Hash
			case "wrong-schema":
				e.Schema = "other"
			}
			if mode != "no-edge" {
				_ = g.AddEdge(e)
			}
			if g.Validate() == nil || g.SortedEdges() != nil {
				t.Fatal("untrusted graph surfaced")
			}
		})
	}
}
func TestKILDA02CycleRawAndFuture(t *testing.T) {
	g := NewKILDA02Graph()
	a := KILDA02FixtureAsset("a", "feature", "A", "b")
	b := KILDA02FixtureAsset("b", "cleaned", "B", "a")
	KILDA02MustAdd(t, g, a, b)
	KILDA02MustEdge(t, g, KILDA02FixtureEdge(a, b))
	KILDA02MustEdge(t, g, KILDA02FixtureEdge(b, a))
	if g.Validate() != KILDA02ErrCycleDetected {
		t.Fatal(g.Validate())
	}
	g = NewKILDA02Graph()
	a = KILDA02FixtureAsset("a", "raw", "A")
	b = KILDA02FixtureAsset("b", "feature", "B", a.ID)
	a.AvailableAt = a.AvailableAt.Add(time.Nanosecond)
	KILDA02MustAdd(t, g, a, b)
	KILDA02MustEdge(t, g, KILDA02FixtureEdge(b, a))
	if g.Validate() == nil {
		t.Fatal("future input")
	}
	g = NewKILDA02Graph()
	a = KILDA02FixtureAsset("a", "raw", "A")
	b = KILDA02FixtureAsset("b", "raw", "B")
	KILDA02MustAdd(t, g, a, b)
	KILDA02MustEdge(t, g, KILDA02FixtureEdge(b, a))
	if g.Validate() == nil {
		t.Fatal("raw child")
	}
}
func TestKILDA02InputAndOutputImmutable(t *testing.T) {
	g := NewKILDA02Graph()
	a := KILDA02FixtureAsset("a", "raw", "A")
	b := KILDA02FixtureAsset("b", "raw", "B")
	c := KILDA02FixtureAsset("c", "feature", "C", b.ID, a.ID)
	KILDA02MustAdd(t, g, a, b, c)
	e := KILDA02FixtureEdge(c, b, a)
	KILDA02MustEdge(t, g, e)
	if c.ParentIDs[0] != b.ID || e.Parents[0] != b.ID {
		t.Fatal("caller sort mutation")
	}
	a.Hash = "bad"
	c.ParentIDs[0] = "bad"
	e.Parents[0] = "bad"
	e.InputHashes[0] = "bad"
	if err := g.Validate(); err != nil {
		t.Fatal(err)
	}
	out := g.SortedEdges()
	out[0].InputHashes[0] = "evil"
	out[0].Parents[0] = "evil"
	out[0].Child = "evil"
	if err := g.Validate(); err != nil {
		t.Fatal(err)
	}
	if g.SortedEdges()[0].Child != "c" || g.SortedEdges()[0].Parents[0] != "b" {
		t.Fatal("output alias")
	}
}
func TestKILDA02IdentityAndBudget(t *testing.T) {
	g := NewKILDA02Graph()
	for i := 0; i < KILDA02MaxAssets; i++ {
		id := fmt.Sprint(i)
		KILDA02MustAdd(t, g, KILDA02FixtureAsset(id, "raw", id))
	}
	if g.AddAsset(KILDA02FixtureAsset("overflow", "raw", "x")) == nil || g.Validate() == nil {
		t.Fatal("asset cap")
	}
	g = NewKILDA02Graph()
	a := KILDA02FixtureAsset("a", "raw", "x")
	b := KILDA02FixtureAsset("b", "raw", "x")
	b.LogicalID = a.LogicalID
	KILDA02MustAdd(t, g, a)
	if g.AddAsset(b) == nil {
		t.Fatal("logical version duplicate")
	}
	g = NewKILDA02Graph()
	a = KILDA02FixtureAsset("a", "raw", "A")
	b = KILDA02FixtureAsset("b", "feature", "B", a.ID)
	KILDA02MustAdd(t, g, a, b)
	edge := KILDA02FixtureEdge(b, a)
	edge.CodeSHA = "invalid"
	if g.AddEdge(edge) == nil || g.Validate() == nil {
		t.Fatal("code identity")
	}
}
func TestKILDA02OrderIndependentAndLegacySingle(t *testing.T) {
	a := KILDA02FixtureAsset("a", "raw", "A")
	b := KILDA02FixtureAsset("b", "feature", "B", a.ID)
	g := NewKILDA02Graph()
	e := KILDA02FixtureEdge(b, a)
	e.Parent = a.ID
	e.Parents = nil
	KILDA02MustEdge(t, g, e)
	KILDA02MustAdd(t, g, b, a)
	if err := g.Validate(); err != nil {
		t.Fatal(err)
	}
	other := NewKILDA02Graph()
	KILDA02MustAdd(t, other, a, b)
	KILDA02MustEdge(t, other, KILDA02FixtureEdge(b, a))
	if !reflect.DeepEqual(g.SortedEdges(), other.SortedEdges()) {
		t.Fatal("noncanonical single")
	}
}

func TestKILDA02OrderedOperandAndZeroDigestRegression(t *testing.T) {
	a := KILDA02FixtureAsset("a", "raw", "A")
	b := KILDA02FixtureAsset("b", "raw", "B")
	c := KILDA02FixtureAsset("c", "feature", "B-A", a.ID, b.ID)
	g := NewKILDA02Graph()
	KILDA02MustAdd(t, g, a, b, c)
	KILDA02MustEdge(t, g, KILDA02FixtureEdge(c, b, a))
	e := g.SortedEdges()
	if len(e) != 1 || e[0].Parents[0] != b.ID || e[0].InputHashes[0] != b.Hash {
		t.Error("noncommutative operand order lost")
	}
	if g.AddEdge(KILDA02FixtureEdge(c, a, b)) == nil {
		t.Error("swapped operand order accepted as idempotent")
	}
	zero := "0000000000000000000000000000000000000000000000000000000000000000"
	if KILDA02SHA(zero) {
		t.Error("zero hash accepted")
	}
}
