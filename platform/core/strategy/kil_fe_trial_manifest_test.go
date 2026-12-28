package strategy

import (
	"math"
	"reflect"
	"strings"
	"testing"
)

func KILFE08hash(c string) string { return strings.Repeat(c, 64) }
func KILFE08fixture() KILFE08Manifest {
	return KILFE08Manifest{
		ExpressionSHA: KILFE08hash("a"), SourceManifestSHA: KILFE08hash("b"), FeatureVersion: "feature-v1", CostEvaluatorVersion: "cost-v1", ComparatorID: "baseline-v1",
		Partitions:  []KILFE08Partition{{KILFE08Train, 100, 200, KILFE08hash("c")}, {KILFE08Development, 215, 300, KILFE08hash("d")}, {KILFE08Sealed, 315, 400, KILFE08hash("e")}},
		SearchRoles: []string{KILFE08Train, KILFE08Development}, DecisionCutoffUTC: 309, LabelHorizonSeconds: 10, EmbargoSeconds: 5, Seed: 42, TrialBudget: 3,
	}
}
func TestKILFE08CanonicalFreezeAndIdentity(t *testing.T) {
	m := KILFE08fixture()
	before := KILFE08fixture()
	a, err := KILFE08Freeze(m)
	if err != nil || !KILFE08validSHA(a.ID) || !reflect.DeepEqual(a.Canonical, before) || !reflect.DeepEqual(m, before) {
		t.Fatal(a, err)
	}
	m.Partitions[0], m.Partitions[2] = m.Partitions[2], m.Partitions[0]
	m.SearchRoles[0], m.SearchRoles[1] = m.SearchRoles[1], m.SearchRoles[0]
	b, err := KILFE08Freeze(m)
	if err != nil || !reflect.DeepEqual(b, a) {
		t.Fatal(b, err)
	}
	// The returned canonical slices share no caller storage.
	m.Partitions[0].ContentSHA = KILFE08hash("f")
	m.SearchRoles[0] = KILFE08Sealed
	if !reflect.DeepEqual(a.Canonical, before) || !reflect.DeepEqual(b.Canonical, before) {
		t.Fatal("aliases input")
	}
	for _, change := range []func(*KILFE08Manifest){
		func(m *KILFE08Manifest) { m.ExpressionSHA = KILFE08hash("f") },
		func(m *KILFE08Manifest) { m.SourceManifestSHA = KILFE08hash("f") },
		func(m *KILFE08Manifest) { m.FeatureVersion = "feature-v2" },
		func(m *KILFE08Manifest) { m.CostEvaluatorVersion = "cost-v2" },
		func(m *KILFE08Manifest) { m.ComparatorID = "other" },
		func(m *KILFE08Manifest) { m.Seed++ },
		func(m *KILFE08Manifest) { m.TrialBudget++ },
		func(m *KILFE08Manifest) { m.Partitions[2].EndUTC++ },
		func(m *KILFE08Manifest) { m.DecisionCutoffUTC++ },
		func(m *KILFE08Manifest) { m.EmbargoSeconds-- },
		func(m *KILFE08Manifest) { m.SearchRoles = []string{KILFE08Train} },
	} {
		x := KILFE08fixture()
		change(&x)
		v, e := KILFE08Freeze(x)
		if e != nil || v.ID == a.ID {
			t.Fatal("unbound contract field", v, e)
		}
	}
}
func TestKILFE08ArchiveProvenanceBudgetAndMalformed(t *testing.T) {
	for _, change := range []func(*KILFE08Manifest){
		func(m *KILFE08Manifest) { m.SourceManifestSHA = "" },
		func(m *KILFE08Manifest) { m.FeatureVersion = "" },
		func(m *KILFE08Manifest) { m.CostEvaluatorVersion = "" },
		func(m *KILFE08Manifest) { m.ComparatorID = "" },
		func(m *KILFE08Manifest) { m.TrialBudget = 1000000000 },
		func(m *KILFE08Manifest) { m.TrialBudget = 0 },
		func(m *KILFE08Manifest) { m.ExpressionSHA = "short" },
		func(m *KILFE08Manifest) { m.ExpressionSHA = KILFE08hash("g") },
		func(m *KILFE08Manifest) { m.ExpressionSHA = KILFE08hash("0") },
		func(m *KILFE08Manifest) { m.Seed = -1 },
		func(m *KILFE08Manifest) { m.ComparatorID = "bad identity" },
		func(m *KILFE08Manifest) { m.Partitions = nil },
		func(m *KILFE08Manifest) { m.Partitions[0].EndUTC = m.Partitions[0].StartUTC },
		func(m *KILFE08Manifest) { m.Partitions[1].Role = KILFE08Train },
		func(m *KILFE08Manifest) { m.Partitions[2].ContentSHA = m.Partitions[0].ContentSHA },
		func(m *KILFE08Manifest) { m.SearchRoles = []string{KILFE08Train, KILFE08Sealed} },
		func(m *KILFE08Manifest) { m.SearchRoles = []string{KILFE08Train, KILFE08Train} },
		func(m *KILFE08Manifest) { m.SearchRoles = []string{KILFE08Development} },
	} {
		x := KILFE08fixture()
		change(&x)
		r, e := KILFE08Freeze(x)
		if e == nil || r.ID != "" {
			t.Fatal("invalid manifest accepted", x, r)
		}
	}
}
func TestKILFE08ExactSplitBoundariesAndOverflow(t *testing.T) {
	m := KILFE08fixture()
	if _, e := KILFE08Freeze(m); e != nil {
		t.Fatal(e)
	}
	for _, change := range []func(*KILFE08Manifest){
		func(m *KILFE08Manifest) { m.Partitions[1].StartUTC = 214 },
		func(m *KILFE08Manifest) { m.Partitions[2].StartUTC = 314 },
		func(m *KILFE08Manifest) { m.Partitions[1].StartUTC = 199 },
		func(m *KILFE08Manifest) { m.LabelHorizonSeconds = 11 },
		func(m *KILFE08Manifest) { m.EmbargoSeconds = 6 },
		func(m *KILFE08Manifest) { m.DecisionCutoffUTC = 308 },
		func(m *KILFE08Manifest) { m.DecisionCutoffUTC = 315 },
		func(m *KILFE08Manifest) { m.LabelHorizonSeconds = 0 },
		func(m *KILFE08Manifest) { m.EmbargoSeconds = -1 },
		func(m *KILFE08Manifest) {
			m.Partitions[2].StartUTC = math.MaxInt64 - 3
			m.Partitions[2].EndUTC = math.MaxInt64
		},
		func(m *KILFE08Manifest) { m.LabelHorizonSeconds = math.MaxInt64 },
		func(m *KILFE08Manifest) { m.EmbargoSeconds = math.MaxInt64 },
	} {
		x := KILFE08fixture()
		change(&x)
		if _, e := KILFE08Freeze(x); e == nil {
			t.Fatal("leak/overflow accepted", x)
		}
	}
}
func TestKILFE08PreserveOutcomeCensusAndConflicts(t *testing.T) {
	f, e := KILFE08Freeze(KILFE08fixture())
	if e != nil {
		t.Fatal(e)
	}
	rows := []KILFE08Outcome{
		{ManifestID: f.ID, Attempt: 3, State: KILFE08Missing},
		{ManifestID: f.ID, Attempt: 2, State: KILFE08Rejected, EvidenceSHA: KILFE08hash("d")},
		{ManifestID: f.ID, Attempt: 1, State: KILFE08Evaluated, HasScore: true, Score: -.4, EvidenceSHA: KILFE08hash("c")},
	}
	before := append([]KILFE08Outcome(nil), rows...)
	out, e := KILFE08AuditOutcomes(f, rows)
	if e != nil || out.Status != "UNKNOWN" || out.Expected != 3 || out.Evaluated != 1 || out.Rejected != 1 || out.Missing != 1 || out.NegativeScores != 1 || out.Records[0].Score != -.4 || !reflect.DeepEqual(rows, before) {
		t.Fatal(out, e)
	}
	shuffled := []KILFE08Outcome{rows[2], rows[0], rows[1]}
	again, e := KILFE08AuditOutcomes(f, shuffled)
	if e != nil || !reflect.DeepEqual(out, again) {
		t.Fatal(again, e)
	}
	empty, e := KILFE08AuditOutcomes(f, nil)
	if e != nil || empty.Missing != 3 || empty.Status != "UNKNOWN" {
		t.Fatal(empty, e)
	}
	rows[0] = KILFE08Outcome{ManifestID: f.ID, Attempt: 3, State: KILFE08Evaluated, HasScore: true, Score: 0, EvidenceSHA: KILFE08hash("f")}
	full, e := KILFE08AuditOutcomes(f, rows)
	if e != nil || full.Status != "COMPLETE_CENSUS_NOT_ACCEPTANCE" || full.Missing != 0 || full.Evaluated != 2 {
		t.Fatal(full, e)
	}
	for _, change := range []func([]KILFE08Outcome){
		func(r []KILFE08Outcome) { r[0].ManifestID = KILFE08hash("a") },
		func(r []KILFE08Outcome) { r[0].Attempt = 4 },
		func(r []KILFE08Outcome) { r[0].Attempt = r[1].Attempt },
		func(r []KILFE08Outcome) { r[0].EvidenceSHA = "" },
		func(r []KILFE08Outcome) { r[0].Score = math.NaN() },
		func(r []KILFE08Outcome) { r[0].State = KILFE08Missing },
		func(r []KILFE08Outcome) { r[0].State = "APPROVED" },
	} {
		v := append([]KILFE08Outcome(nil), rows...)
		change(v)
		if r, e := KILFE08AuditOutcomes(f, v); e == nil || r.ManifestID != "" {
			t.Fatal("invalid receipt", r, e)
		}
	}
	f.Canonical.Seed++
	if _, e := KILFE08AuditOutcomes(f, rows); e == nil {
		t.Fatal("mutated manifest accepted")
	}
}
