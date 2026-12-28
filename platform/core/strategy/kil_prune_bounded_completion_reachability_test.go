package strategy

import (
	"fmt"
	"reflect"
	"testing"
)

func kilprn02State(id string, term bool, to ...string) KILPRN02State {
	return KILPRN02State{ID: id, TerminalKnown: true, TerminalCompatible: term, SuccessorsKnown: true, Successors: to}
}
func kilprn02Graph(states ...KILPRN02State) KILPRN02Graph {
	return KILPRN02Graph{SnapshotID: "fixture1", ContextID: "reg-grammar", RuleVersion: "v1", Complete: true, States: states}
}
func kilprn02Check(t *testing.T, g KILPRN02Graph, start string, b int, status string, steps int, path []string) {
	t.Helper()
	r, e := KILPRN02ComputeBoundedReachability(g, start, b)
	if e != nil || r.Status != status || r.MinOperations != steps || !reflect.DeepEqual(r.Witness, path) || r.Reachable != (status == KILPRN02StatusReachable) || r.CanPrune != (status == KILPRN02StatusUnreachable) || r.Budget != b || r.SnapshotID != g.SnapshotID {
		t.Fatalf("got %+v err=%v want %s %d %v", r, e, status, steps, path)
	}
}
func TestKILPRN02DeadEndExactCapAndCycle(t *testing.T) {
	g := kilprn02Graph(kilprn02State("dead", false), kilprn02State("A", false, "B"), kilprn02State("B", false, "A", "T"), kilprn02State("T", true), kilprn02State("loop", false, "loop"))
	kilprn02Check(t, g, "dead", 5, KILPRN02StatusUnreachable, -1, nil)
	kilprn02Check(t, g, "A", 2, KILPRN02StatusReachable, 2, []string{"A", "B", "T"})
	kilprn02Check(t, g, "A", 1, KILPRN02StatusUnreachable, -1, nil)
	kilprn02Check(t, g, "T", 0, KILPRN02StatusReachable, 0, []string{"T"})
	kilprn02Check(t, g, "A", 0, KILPRN02StatusUnreachable, -1, nil)
	kilprn02Check(t, g, "loop", 100, KILPRN02StatusUnreachable, -1, nil)
}
func TestKILPRN02IncompleteReg1Unknown(t *testing.T) {
	g := kilprn02Graph(kilprn02State("A", false, "Reg1"), kilprn02State("Reg1", false))
	g.States[1].TerminalKnown = false
	kilprn02Check(t, g, "A", 5, KILPRN02StatusUnknown, -1, nil)
	g.States[1].TerminalKnown = true
	g.States[1].SuccessorsKnown = false
	kilprn02Check(t, g, "A", 5, KILPRN02StatusUnknown, -1, nil)
	g.States[1].SuccessorsKnown = true
	g.States[1].Successors = []string{"Reg2"}
	kilprn02Check(t, g, "A", 5, KILPRN02StatusUnknown, -1, nil)
	g.States[1].Successors = nil
	g.Complete = false
	kilprn02Check(t, g, "A", 5, KILPRN02StatusUnknown, -1, nil)
	g.Complete = true
	kilprn02Check(t, g, "not-listed", 5, KILPRN02StatusUnknown, -1, nil)
	// Incomplete graph with one known positive path cannot certify *minimum*
	// or a complete impossibility. It remains unknown instead of guessing.
	g = kilprn02Graph(kilprn02State("A", false, "T", "missing"), kilprn02State("T", true))
	kilprn02Check(t, g, "A", 1, KILPRN02StatusUnknown, -1, nil)
}
func TestKILPRN02OriginalNoCapCounterexample(t *testing.T) {
	g := kilprn02Graph(kilprn02State("root", false))
	for i := 0; i < 5000; i++ {
		g.States = append(g.States, kilprn02State(fmt.Sprintf("extra%d", i), false))
	}
	if r, e := KILPRN02ComputeBoundedReachability(g, "root", 1); e == nil || r.Status != KILPRN02StatusInvalid || r.CanPrune || r.Reachable || r.Witness != nil {
		t.Fatalf("oversize graph accepted: %+v %v", r, e)
	}
}
func TestKILPRN02ArchivedOverflowFixtureCorrection(t *testing.T) {
	// Original red test omitted every depth-3 leaf while asserting no unknown.
	// Keep the missing-leaf negative outcome; only an explicitly completed
	// graph certifies that the whole reachable table has no terminal.
	g := kilprn02Graph()
	var build func(string, int)
	build = func(id string, d int) {
		var to []string
		if d > 0 {
			for i := 0; i < 10; i++ {
				child := fmt.Sprintf("%s%d", id, i)
				to = append(to, child)
				build(child, d-1)
			}
		}
		g.States = append(g.States, kilprn02State(id, false, to...))
	}
	build("S", 3)
	kilprn02Check(t, g, "S", 5, KILPRN02StatusUnreachable, -1, nil)
	g.States = g.States[1:] // omit a leaf
	kilprn02Check(t, g, "S", 5, KILPRN02StatusUnknown, -1, nil)
}
func TestKILPRN02WitnessAndImmutableInput(t *testing.T) {
	g := kilprn02Graph(kilprn02State("A", false, "C", "B"), kilprn02State("B", false, "T"), kilprn02State("C", false, "D", "T"), kilprn02State("D", false, "T"), kilprn02State("T", true))
	before := kilprn02Graph()
	before.States = append([]KILPRN02State(nil), g.States...)
	for i := range before.States {
		before.States[i].Successors = append([]string(nil), before.States[i].Successors...)
	}
	kilprn02Check(t, g, "A", 2, KILPRN02StatusReachable, 2, []string{"A", "B", "T"})
	if !reflect.DeepEqual(before, g) {
		t.Fatal("input mutated")
	}
	r, e := KILPRN02ComputeBoundedReachability(g, "A", 2)
	if e != nil {
		t.Fatal(e)
	}
	r.Witness[0] = "tampered"
	g.States[0].Successors[0], g.States[0].Successors[1] = g.States[0].Successors[1], g.States[0].Successors[0]
	for i, j := 0, len(g.States)-1; i < j; i, j = i+1, j-1 {
		g.States[i], g.States[j] = g.States[j], g.States[i]
	}
	kilprn02Check(t, g, "A", 2, KILPRN02StatusReachable, 2, []string{"A", "B", "T"})
}
func TestKILPRN02BoundsAndMalformed(t *testing.T) {
	g := kilprn02Graph(kilprn02State("A", false))
	for _, b := range []int{-1, int(^uint(0) >> 1), KILPRN02MaxBudget + 1} {
		r, e := KILPRN02ComputeBoundedReachability(g, "A", b)
		if e == nil || r.CanPrune || r.Reachable || r.Status != KILPRN02StatusInvalid {
			t.Fatal(r, e)
		}
	}
	over := kilprn02Graph(kilprn02State("A", false, make([]string, KILPRN02MaxEdges+1)...))
	if r, e := KILPRN02ComputeBoundedReachability(over, "A", 1); e == nil || r.CanPrune || r.Status != KILPRN02StatusInvalid {
		t.Fatal(r, e)
	}
	for _, bad := range []KILPRN02Graph{
		kilprn02Graph(kilprn02State("A", false), kilprn02State("A", true)),
		kilprn02Graph(kilprn02State("A", false, "A", "A")),
		kilprn02Graph(kilprn02State(" ", false)),
		kilprn02Graph(KILPRN02State{ID: "A", TerminalCompatible: true, TerminalKnown: false}),
	} {
		if r, e := KILPRN02ComputeBoundedReachability(bad, "A", 1); e == nil || r.CanPrune || r.Reachable || r.Witness != nil || r.Status != KILPRN02StatusInvalid {
			t.Fatal(r, e)
		}
	}
}

// Independent bounded sequence enumeration: no seen set, no shortest-path
// queue, enumerates all tiny paths to declared budget and retains minimum.
func kilprn02Oracle(g KILPRN02Graph, id string, b int) int {
	var st KILPRN02State
	for _, s := range g.States {
		if s.ID == id {
			st = s
			break
		}
	}
	if st.TerminalCompatible {
		return 0
	}
	if b == 0 {
		return -1
	}
	best := -1
	for _, to := range st.Successors {
		n := kilprn02Oracle(g, to, b-1)
		if n >= 0 && (best < 0 || n+1 < best) {
			best = n + 1
		}
	}
	return best
}
func TestKILPRN02IndependentEnumeration(t *testing.T) {
	ids := []string{"A", "B", "C"}
	// All 512 directed graphs on three states including cycles/self loops,
	// with eight terminal assignments and budgets 0..3.
	for edges := 0; edges < 512; edges++ {
		for terms := 0; terms < 8; terms++ {
			g := kilprn02Graph()
			for i, id := range ids {
				var to []string
				for j, k := range ids {
					if edges&(1<<(i*3+j)) != 0 {
						to = append(to, k)
					}
				}
				g.States = append(g.States, kilprn02State(id, terms&(1<<i) != 0, to...))
			}
			for b := 0; b <= 3; b++ {
				want := kilprn02Oracle(g, "A", b)
				got, e := KILPRN02ComputeBoundedReachability(g, "A", b)
				if e != nil || got.MinOperations != want || got.Reachable != (want >= 0) || got.CanPrune != (want < 0) {
					t.Fatalf("oracle mismatch edges=%d terms=%d budget=%d got=%+v err=%v expected=%d", edges, terms, b, got, e, want)
				}
			}
		}
	}
}
