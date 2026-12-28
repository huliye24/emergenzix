package strategy

import (
	"encoding/hex"
	"math"
	"sort"
	"strings"
)

const KILFE06MaxWindows = 256
const KILFE06MaxSamples = 1000000

type KILFE06Identity struct{ Scope, FactorHash, Dataset, Cohort, Split, HoldoutID, MetricVersion, CostVersion, FactorOrientation string }
type KILFE06Window struct {
	ID         string
	Start, End int64
	Planned    int
}
type KILFE06HoldoutUse struct {
	Dataset, Cohort, Split, HoldoutID, ProofID string
	Start, End                                 int64
}
type KILFE06Plan struct {
	Identity             KILFE06Identity
	FrozenAt, Cutoff     int64
	Windows              []KILFE06Window
	MinValid, MinWindows int
	PriorHoldouts        []KILFE06HoldoutUse
}
type KILFE06WindowReceipt struct {
	Identity                KILFE06Identity
	WindowID, ProofID       string
	Start, End, AvailableAt int64
	Planned, Valid          int
}
type KILFE06Metric struct {
	Name, Unit, Direction string
	Known                 bool
	Value                 float64
}
type KILFE06Evidence struct {
	Identity                      KILFE06Identity
	Cutoff, AvailableAt           int64
	AggregateProofID, CostProofID string
	Planned, Valid                int
	CostKnown                     bool
	Windows                       []KILFE06WindowReceipt
	Metrics                       []KILFE06Metric
}
type KILFE06Report struct {
	Identity                                      KILFE06Identity
	Status                                        string
	StructuralEligible, ActualVerified            bool
	Planned, Valid, ExpectedWindows, ValidWindows int
	Vector                                        []KILFE06Metric
	Reasons                                       []string
}

func KILFE06id(s string) bool {
	return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s && !strings.ContainsAny(s, "\x00\n\r\t")
}
func KILFE06sha(s string) bool {
	if len(s) != 64 || s != strings.ToLower(s) || s == strings.Repeat("0", 64) {
		return false
	}
	_, e := hex.DecodeString(s)
	return e == nil
}
func KILFE06finite(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }

// Accept only caller-supplied precomputed metrics. Each reported axis has a
// fixed unit and comparison direction. Net IC is signed as declared by the
// frozen factor orientation; negative findings remain structural evidence.
// No recomputation, normalization, dominance optimizer, holdout authorization
// or empirical alpha assertion. Prior holdout ledger is caller-declared and
// must be independently maintained; this stateless primitive verifies only
// the supplied census, not unseen real usage.
func KILFE06Score(p KILFE06Plan, e KILFE06Evidence) KILFE06Report {
	bad := func(reason string) KILFE06Report { return KILFE06Report{Status: "INVALID", Reasons: []string{reason}} }
	id := p.Identity
	for _, s := range []string{id.Dataset, id.Cohort, id.Split, id.HoldoutID, id.MetricVersion, id.CostVersion} {
		if !KILFE06id(s) {
			return bad("INVALID_IDENTITY")
		}
	}
	if id.Scope != "SYNTHETIC_OFFLINE" || !KILFE06sha(id.FactorHash) || (id.FactorOrientation != "POSITIVE" && id.FactorOrientation != "NEGATIVE") || p.FrozenAt <= 0 || p.Cutoff <= p.FrozenAt || len(p.Windows) == 0 || len(p.Windows) > KILFE06MaxWindows || len(e.Windows) > len(p.Windows) || len(p.PriorHoldouts) > KILFE06MaxWindows || p.MinValid < 2 || p.MinValid > KILFE06MaxSamples || p.MinWindows < 1 || p.MinWindows > len(p.Windows) {
		return bad("INVALID_PLAN")
	}
	expected := map[string]KILFE06Window{}
	planned := 0
	first, last := int64(0), int64(0)
	for _, w := range p.Windows {
		if !KILFE06id(w.ID) || w.Start < p.FrozenAt || w.End <= w.Start || w.End > p.Cutoff || w.Start < last || w.Planned <= 0 || w.Planned > KILFE06MaxSamples-planned {
			return bad("INVALID_WINDOWS")
		}
		if _, ok := expected[w.ID]; ok {
			return bad("DUPLICATE_WINDOW")
		}
		expected[w.ID] = w
		planned += w.Planned
		if first == 0 {
			first = w.Start
		}
		last = w.End
	}
	if p.MinValid > planned {
		return bad("INVALID_MINIMUM")
	}
	priorProof := map[string]bool{}
	for _, h := range p.PriorHoldouts {
		if !KILFE06id(h.Dataset) || !KILFE06id(h.Cohort) || !KILFE06id(h.Split) || !KILFE06id(h.HoldoutID) || !KILFE06sha(h.ProofID) || h.Start <= 0 || h.End <= h.Start || priorProof[h.ProofID] {
			return bad("INVALID_PRIOR_HOLDOUT_LEDGER")
		}
		priorProof[h.ProofID] = true
		// Cohort labels do not establish disjoint underlying observations.
		// Conservatively reject overlap in the same dataset even after relabeling.
		if h.HoldoutID == id.HoldoutID || h.Dataset == id.Dataset && (h.Split == id.Split || h.Start < last && first < h.End) {
			return bad("HOLDOUT_REUSE")
		}
	}
	if e.Identity != id || e.Cutoff != p.Cutoff || e.Planned != planned || e.Valid < 0 || e.Valid > planned || !KILFE06sha(e.AggregateProofID) || priorProof[e.AggregateProofID] || e.AvailableAt < last || e.AvailableAt > p.Cutoff {
		return bad("INVALID_AGGREGATE_IDENTITY")
	}
	if e.CostKnown && (!KILFE06sha(e.CostProofID) || e.CostProofID == e.AggregateProofID || priorProof[e.CostProofID]) || !e.CostKnown && e.CostProofID != "" {
		return bad("INVALID_COST_PROOF")
	}
	seen := map[string]bool{}
	proof := map[string]bool{e.AggregateProofID: true}
	if e.CostKnown {
		proof[e.CostProofID] = true
	}
	valid, windows := 0, 0
	for _, r := range e.Windows {
		w, ok := expected[r.WindowID]
		if !ok || seen[r.WindowID] || r.Identity != id || r.Start != w.Start || r.End != w.End || r.Planned != w.Planned || r.Valid < 0 || r.Valid > r.Planned || !KILFE06sha(r.ProofID) || proof[r.ProofID] || priorProof[r.ProofID] || r.AvailableAt < r.End || r.AvailableAt > e.AvailableAt {
			return bad("INVALID_WINDOW_RECEIPT")
		}
		seen[r.WindowID] = true
		proof[r.ProofID] = true
		valid += r.Valid
		if r.Valid > 0 {
			windows++
		}
	}
	if e.Valid != valid {
		return bad("INVALID_VALID_DENOMINATOR")
	}
	type spec struct {
		unit, dir string
		min, max  float64
	}
	specs := map[string]spec{"NET_IC": {"CORRELATION", "MAX", -1, 1}, "IC_UNCERTAINTY": {"CORRELATION", "MIN", 0, 2}, "TEMPORAL_STABILITY": {"FRACTION", "MAX", 0, 1}, "CROSS_ASSET_STABILITY": {"FRACTION", "MAX", 0, 1}, "TURNOVER": {"FRACTION_PER_WINDOW", "MIN", 0, 1}, "COST_SENSITIVITY": {"DECLARED_BP_PER_WINDOW", "MIN", 0, 1000000}, "MISSINGNESS": {"FRACTION", "MIN", 0, 1}}
	r := KILFE06Report{Identity: id, Status: "UNKNOWN", Planned: planned, Valid: valid, ExpectedWindows: len(expected), ValidWindows: windows}
	if len(e.Metrics) > len(specs) {
		return bad("EXTRA_METRICS")
	}
	seenM := map[string]bool{}
	known := 0
	for _, m := range e.Metrics {
		s, ok := specs[m.Name]
		if !ok || seenM[m.Name] || m.Unit != s.unit || m.Direction != s.dir {
			return bad("INVALID_METRIC_IDENTITY")
		}
		seenM[m.Name] = true
		if !m.Known {
			if m.Value != 0 {
				return bad("UNKNOWN_METRIC_PAYLOAD")
			}
			continue
		}
		if !KILFE06finite(m.Value) || m.Value < s.min || m.Value > s.max {
			return bad("INVALID_METRIC_VALUE")
		}
		if m.Name == "MISSINGNESS" && math.Abs(m.Value-float64(planned-valid)/float64(planned)) > 1e-12 {
			return bad("INVALID_MISSINGNESS_DENOMINATOR")
		}
		known++
	}
	if len(seen) != len(expected) {
		r.Reasons = append(r.Reasons, "MISSING_WINDOW_RECEIPTS")
	}
	if valid < p.MinValid || windows < p.MinWindows {
		r.Reasons = append(r.Reasons, "INSUFFICIENT_EVIDENCE")
	}
	if !e.CostKnown {
		r.Reasons = append(r.Reasons, "UNKNOWN_COST")
	}
	if known != len(specs) {
		r.Reasons = append(r.Reasons, "UNKNOWN_METRICS")
	}
	if len(r.Reasons) > 0 {
		return r
	}
	r.Vector = append([]KILFE06Metric(nil), e.Metrics...)
	sort.Slice(r.Vector, func(i, j int) bool { return r.Vector[i].Name < r.Vector[j].Name })
	r.StructuralEligible = true
	r.Status = "STRUCTURAL_ELIGIBILITY_ONLY"
	return r
}
