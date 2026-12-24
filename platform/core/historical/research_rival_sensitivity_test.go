package historical

import (
	"math"
	"testing"
)

func TestH197_AnalyzeRivalSensitivityBasic(t *testing.T) {
	vocab := []string{"A", "B", "C"}
	obs := []RivalObservation{
		{ID: "1", Group: "A", Diff: 2.0},
		{ID: "2", Group: "A", Diff: 4.0},
		{ID: "3", Group: "B", Diff: -1.0},
		{ID: "4", Group: "B", Diff: -3.0},
	}
	res := rivalMoments(obs, vocab)

	// per group stats
	if got, want := res.PerGroup["A"].Count, 2; got != want {
		t.Fatalf("group A count %d want %d", got, want)
	}
	if got := res.PerGroup["A"].Mean; got != 3.0 {
		t.Fatalf("group A mean %v want 3.0", got)
	}
	if got, want := res.PerGroup["B"].Count, 2; got != want {
		t.Fatalf("group B count %d want %d", got, want)
	}
	if got := res.PerGroup["B"].Mean; got != -2.0 {
		t.Fatalf("group B mean %v want -2.0", got)
	}
	if res.PerGroup["C"].Count != 0 {
		t.Fatalf("group C count should be 0, got %d", res.PerGroup["C"].Count)
	}
	if !math.IsNaN(res.PerGroup["C"].Mean) {
		t.Fatalf("group C mean should be NaN, got %v", res.PerGroup["C"].Mean)
	}

	// overall mean
	if got := res.OverallMean; got != 0.5 {
		t.Fatalf("overall mean %v want 0.5", got)
	}

	// leave‑one‑out stats
	if got := res.LeaveOneOut["A"].Mean; got != -2.0 {
		t.Fatalf("leave one A mean %v want -2.0", got)
	}
	if got := res.LeaveOneOut["B"].Mean; got != 3.0 {
		t.Fatalf("leave one B mean %v want 3.0", got)
	}

	// min/max mean
	if got := res.MinMean; got != -2.0 {
		t.Fatalf("min mean %v want -2.0", got)
	}
	if got := res.MaxMean; got != 3.0 {
		t.Fatalf("max mean %v want 3.0", got)
	}

	// max change
	if got := res.MaxChange; got != 2.5 {
		t.Fatalf("max change %v want 2.5", got)
	}
}

func TestH197_AnalyzeRivalSensitivityNoRemainingGroup(t *testing.T) {
	vocab := []string{"X"}
	obs := []RivalObservation{{ID: "1", Group: "X", Diff: 5.0}}
	res := rivalMoments(obs, vocab)
	if res.LeaveOneOut["X"].Count != 0 || !math.IsNaN(res.LeaveOneOut["X"].Mean) {
		t.Fatalf("leave one for sole group should be undefined, got %v/%d", res.LeaveOneOut["X"].Mean, res.LeaveOneOut["X"].Count)
	}
	if !math.IsNaN(res.MaxChange) {
		t.Fatalf("max change should be NaN for single group, got %v", res.MaxChange)
	}
}

func TestFrozenRival(t *testing.T) {
	rows := []RivalRow{{"c", RivalObservation{"a", "A", 1}}, {"c", RivalObservation{"b", "B", -1}}, {"c", RivalObservation{"c", "A", 3}}}
	g := []string{"B", "A", "C"}
	r, e := RivalSensitivity("c", g, rows)
	if e != nil || r.MinExcluding != -1 || r.MaxExcluding != 2 || r.Groups[0] != "A" || g[0] != "B" {
		t.Fatal(r, e)
	}
	for _, v := range []RivalRow{{"c", RivalObservation{"d", "A", math.NaN()}}, {"c", RivalObservation{"d", "X", 1}}, rows[0], {"other", RivalObservation{"d", "A", 1}}} {
		if _, e := RivalSensitivity("c", g, append(rows, v)); e == nil {
			t.Fatal(v)
		}
	}
}
func TestH197_AnalyzeRivalSensitivityInputImmutability(t *testing.T) {
	vocab := []string{"A"}
	obs := []RivalObservation{{ID: "1", Group: "A", Diff: 2.0}}
	_ = rivalMoments(obs, vocab)
	if len(obs) != 1 {
		t.Fatalf("input slice modified, length %d", len(obs))
	}
}

func TestRivalExclusionReference(t *testing.T) {
	rows := []RivalRow{{"c", RivalObservation{"a", "A", 9}}, {"c", RivalObservation{"b", "B", -4}}, {"c", RivalObservation{"d", "A", 3}}, {"c", RivalObservation{"c", "C", 1}}}
	r, e := RivalSensitivity("c", []string{"A", "B", "C"}, rows)
	if e != nil {
		t.Fatal(e)
	}
	for _, id := range r.Groups {
		sum, n := 0., 0
		for _, v := range rows {
			if v.Group != id {
				sum += v.Diff
				n++
			}
		}
		if r.LeaveOneOut[id].Count != n || math.Abs(r.LeaveOneOut[id].Mean-sum/float64(n)) > 1e-12 {
			t.Fatal(id)
		}
	}
}
