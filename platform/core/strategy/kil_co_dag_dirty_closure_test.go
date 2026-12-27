package strategy

import (
	"reflect"
	"testing"
)

func kilco07Graph() []KILCO07Node {
	return []KILCO07Node{
		{ID: "a", Version: "v1", Hash: "h1"},
		{ID: "b", Version: "v1", Hash: "h1", Upstream: []string{"a"}},
		{ID: "c", Version: "v1", Hash: "h1", Upstream: []string{"a"}},
		{ID: "d", Version: "v1", Hash: "h1", Upstream: []string{"b", "c"}},
		{ID: "e", Version: "v1", Hash: "h1", Upstream: []string{"d"}},
		{ID: "f", Version: "v1", Hash: "h1"},
	}
}

func TestKILCO07DiamondRevision(t *testing.T) {
	nodes := kilco07Graph()
	before := append([]KILCO07Node(nil), nodes...)
	got, err := KILCO07DirtyClosure(nodes, []KILCO07Change{{ID: "b", Version: "v2", Hash: "h2"}})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"b", "d", "e"}
	if !reflect.DeepEqual(got.Dirty, want) || got.Hold {
		t.Fatalf("dirty closure %v want %v (hold=%v)", got.Dirty, want, got.Hold)
	}
	if !reflect.DeepEqual(nodes, before) {
		t.Fatal("input mutated")
	}
}

func TestKILCO07CutoffAndSharedCache(t *testing.T) {
	got, err := KILCO07DirtyClosure(kilco07Graph(), []KILCO07Change{{ID: "c", Version: "v1", Hash: "h2"}})
	if err != nil || !reflect.DeepEqual(got.Dirty, []string{"c", "d", "e"}) {
		t.Fatalf("cutoff/hash change wrong: %+v err=%v", got, err)
	}
}

func TestKILCO07UnknownChangeHoldsAndCycleRejects(t *testing.T) {
	got, err := KILCO07DirtyClosure(kilco07Graph(), []KILCO07Change{{ID: "missing", Version: "v2", Hash: "h2"}})
	if err != nil || !got.Hold || len(got.Dirty) != 6 {
		t.Fatalf("unknown change must hold/recompute all: %+v err=%v", got, err)
	}
	cycle := []KILCO07Node{
		{ID: "x", Version: "v1", Hash: "h1", Upstream: []string{"y"}},
		{ID: "y", Version: "v1", Hash: "h1", Upstream: []string{"x"}},
	}
	if _, err := KILCO07DirtyClosure(cycle, nil); err == nil {
		t.Fatal("cycle must be rejected")
	}
}

func TestKILCO07UnchangedUnrelatedBranch(t *testing.T) {
	got, err := KILCO07DirtyClosure(kilco07Graph(), []KILCO07Change{{ID: "a", Version: "v1", Hash: "h1"}})
	if err != nil || len(got.Dirty) != 0 {
		t.Fatalf("identical identity should not dirty: %+v err=%v", got, err)
	}
}
