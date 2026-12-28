package historical

import (
	"math"
	"reflect"
	"testing"
)

func Dwell269Fixture() (DwellPlan, []DwellFrozenObservation) {
	p := DwellPlan{Identity: DwellIdentity{Dwell269Scope, "synthetic-source", "dataset-v1", "state-v1", "UTC_UNIX_MS"}, Assets: []string{"a", "b"}, States: []string{"A", "B"}, Upper: []int{1, 2, 6}, FrozenAt: 1, Start: 1, Step: 1, Cutoff: 6}
	old := []DwellObservation{{"a", "A", 1, 1}, {"a", "B", 2, 2}, {"a", "B", 3, 3}, {"a", "A", 4, 4}, {"a", "B", 6, 6}, {"b", "A", 6, 6}}
	rows := make([]DwellFrozenObservation, len(old))
	for i, x := range old {
		rows[i] = DwellFrozenObservation{p.Identity, x}
	}
	return p, rows
}
func TestDwell269ManualEpisodesAndDenominators(t *testing.T) {
	p, v := Dwell269Fixture()
	before := append([]DwellFrozenObservation(nil), v...)
	r, ok := StateDwellFrozen(p, v)
	if !ok || r.Status != "SYNTHETIC_DESCRIPTIVE_ONLY" || r.ActualVerified || r.Expected != 12 || r.Observed != 6 || r.Received != 6 || r.Missing != 6 || r.Late != 0 ||
		len(r.Episodes) != 5 || r.KnownOnsets != 2 || r.LeftTruncated != 3 || r.Completed != 1 || r.GapCensored != 1 || r.TerminalCensored != 0 || !reflect.DeepEqual(before, v) {
		t.Fatal(r, ok)
	}
	a, b := r.Table["A"], r.Table["B"]
	if a[0].AtRisk != 1 || a[0].GapCensored != 1 || a[0].Censored != 1 || a[0].ExitRate == nil || *a[0].ExitRate != 0 ||
		b[0].AtRisk != 1 || b[1].AtRisk != 1 || b[1].Exits != 1 || b[1].ExitRate == nil || *b[1].ExitRate != 1 || b[2].Defined || b[2].ExitRate != nil || b[2].Status != "UNKNOWN" {
		t.Fatal(a, b)
	}
	if r.Episodes[0].LeftReason != "WINDOW_START" || r.Episodes[1].Left || r.Episodes[1].EndReason != "EXIT" ||
		r.Episodes[2].EndReason != "GAP" || r.Episodes[3].LeftReason != "AFTER_GAP" || r.Episodes[3].EndReason != "CUTOFF" ||
		r.Episodes[4].LeftReason != "AFTER_GAP" || r.Assets[0].Observed != 5 || r.Assets[1].Observed != 1 {
		t.Fatal(r)
	}
	// Different asset roster/interleaving does not change ordered episodes or counts.
	p.Assets = []string{"b", "a"}
	v = append([]DwellFrozenObservation{v[5]}, v[:5]...)
	again, ok := StateDwellFrozen(p, v)
	if !ok || !reflect.DeepEqual(again, r) {
		t.Fatal(again, r)
	}
}
func TestDwell269GapVsCutoffLateAndConstant(t *testing.T) {
	p, _ := Dwell269Fixture()
	p.Assets = []string{"a"}
	p.Cutoff = 5
	obs := []DwellObservation{{"a", "A", 1, 1}, {"a", "B", 2, 2}, {"a", "A", 4, 4}, {"a", "B", 5, 5}}
	v := []DwellFrozenObservation{}
	for _, x := range obs {
		v = append(v, DwellFrozenObservation{p.Identity, x})
	}
	r, ok := StateDwellFrozen(p, v)
	if !ok || r.Episodes[1].EndReason != "GAP" || r.Episodes[3].EndReason != "CUTOFF" ||
		r.Table["B"][0].GapCensored != 1 || r.Table["B"][0].TerminalCensored != 1 || r.Table["B"][0].AtRisk != 2 {
		t.Fatal(r)
	}
	// Late future state payload is not consulted; earlier known B is censored
	// by trailing gap, not declared an exit or looked ahead to the actual state.
	v = v[:2]
	v = append(v, DwellFrozenObservation{p.Identity, DwellObservation{"a", "FUTURE_NOT_IN_ROSTER", 3, 7}})
	r, ok = StateDwellFrozen(p, v)
	if !ok || r.Received != 3 || r.Late != 1 || r.Observed != 2 || r.Missing != 3 || r.Episodes[1].EndReason != "TRAILING_GAP" || r.GapCensored != 1 || r.Completed != 0 {
		t.Fatal(r)
	}
	v = []DwellFrozenObservation{}
	for i := int64(1); i <= 5; i++ {
		v = append(v, DwellFrozenObservation{p.Identity, DwellObservation{"a", "A", i, i}})
	}
	r, ok = StateDwellFrozen(p, v)
	if !ok || r.Status != "UNKNOWN_INSUFFICIENT_KNOWN_ONSETS" || r.KnownOnsets != 0 || r.LeftTruncated != 1 || len(r.Episodes) != 1 ||
		r.Episodes[0].EndReason != "CUTOFF" || r.Table["A"][0].ExitRate != nil {
		t.Fatal(r)
	}
	r, ok = StateDwellFrozen(p, nil)
	if !ok || r.Expected != 5 || r.Missing != 5 || r.Observed != 0 || r.Status != "UNKNOWN_INSUFFICIENT_KNOWN_ONSETS" {
		t.Fatal(r)
	}
}
func TestDwell269InvalidAndLegacy(t *testing.T) {
	p, _ := Dwell269Fixture()
	if r, ok := StateDwell(nil, p.Assets, p.States, p.Upper, p.Start, p.Step, p.Cutoff); ok || r.Status != "UNKNOWN_UNBOUND_IDENTITY" || r.Table != nil {
		t.Fatal(r)
	}
	for _, alter := range []func(*DwellPlan, []DwellFrozenObservation){
		func(p *DwellPlan, v []DwellFrozenObservation) { v[1] = v[0] },
		func(p *DwellPlan, v []DwellFrozenObservation) { v[0], v[1] = v[1], v[0] },
		func(p *DwellPlan, v []DwellFrozenObservation) { v[0].Identity.DatasetVersion = "v2" },
		func(p *DwellPlan, v []DwellFrozenObservation) { v[0].Identity.StateVersion = "v2" },
		func(p *DwellPlan, v []DwellFrozenObservation) { v[0].Identity.Source = "different" },
		func(p *DwellPlan, v []DwellFrozenObservation) { v[0].Observation.Available = 0 },
		func(p *DwellPlan, v []DwellFrozenObservation) { v[0].Observation.State = "UNKNOWN" },
		func(p *DwellPlan, v []DwellFrozenObservation) { p.Step = 2 },
		func(p *DwellPlan, v []DwellFrozenObservation) { p.Cutoff = math.MaxInt64 },
		func(p *DwellPlan, v []DwellFrozenObservation) { p.FrozenAt = p.Start + 1 },
		func(p *DwellPlan, v []DwellFrozenObservation) { p.Assets = []string{"a", "a"} },
		func(p *DwellPlan, v []DwellFrozenObservation) { p.States = []string{"A", "A"} },
		func(p *DwellPlan, v []DwellFrozenObservation) { p.Upper = []int{1, 1, 6} },
		func(p *DwellPlan, v []DwellFrozenObservation) { p.Identity.Scope = "REAL_MARKET" },
		func(p *DwellPlan, v []DwellFrozenObservation) { p.States = []string{"A", "UNKNOWN"} },
		func(p *DwellPlan, v []DwellFrozenObservation) { p.Identity.DatasetVersion = "unknown" },
	} {
		p, v := Dwell269Fixture()
		alter(&p, v)
		if r, ok := StateDwellFrozen(p, v); ok || r.Status != "INVALID" || r.Table != nil || r.Expected != 0 {
			t.Fatal(r)
		}
	}
}
func TestDwell269IndependentSlotReference(t *testing.T) {
	for seed := 0; seed < 64; seed++ {
		p, _ := Dwell269Fixture()
		p.Assets = []string{"a"}
		p.Cutoff = 12
		p.Upper = []int{1, 3, 6, 12}
		states := make([]string, 12)
		rows := []DwellFrozenObservation{}
		for i := range states {
			k := (i*i + seed*7 + i*3 + seed/3) % 7
			if k == 0 || k == 1 {
				continue
			}
			s := "A"
			if k >= 4 {
				s = "B"
			}
			states[i] = s
			rows = append(rows, DwellFrozenObservation{p.Identity, DwellObservation{"a", s, int64(i + 1), int64(i + 1)}})
		}
		r, ok := StateDwellFrozen(p, rows)
		if !ok {
			t.Fatal(seed)
		}
		type count struct{ risk, exit, gap, terminal int }
		ref := map[string][4]count{"A": {}, "B": {}}
		// Independent per-slot onset reference: only observed immediately
		// preceding different labels establish age zero; no episode reuse.
		for i := 1; i < len(states); i++ {
			s := states[i]
			if s == "" || states[i-1] == "" || s == states[i-1] {
				continue
			}
			age := 1
			for i+age < len(states) && states[i+age] == s {
				age++
			}
			reason := 0
			if i+age == len(states) {
				reason = 2
			} else if states[i+age] == "" {
				reason = 1
			}
			table := ref[s]
			low := 1
			for k, up := range p.Upper {
				if age >= low {
					table[k].risk++
				}
				if age >= low && age <= up {
					switch reason {
					case 0:
						table[k].exit++
					case 1:
						table[k].gap++
					case 2:
						table[k].terminal++
					}
				}
				low = up + 1
			}
			ref[s] = table
		}
		for state, table := range ref {
			for k, w := range table {
				got := r.Table[state][k]
				if got.AtRisk != w.risk || got.Exits != w.exit || got.GapCensored != w.gap || got.TerminalCensored != w.terminal || got.Censored != w.gap+w.terminal {
					t.Fatal(seed, state, k, got, w)
				}
				if w.risk == 0 {
					if got.ExitRate != nil || got.Defined {
						t.Fatal(seed, got)
					}
				} else if got.ExitRate == nil || *got.ExitRate != float64(w.exit)/float64(w.risk) || !got.Defined {
					t.Fatal(seed, got)
				}
			}
		}
	}
}
