package historical

import (
	"fmt"
	"math"
	"math/big"
	"sort"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const ME14MaxPairs = 10000
const ME14SyntheticScope = "SYNTHETIC_OFFLINE"
const ME14Unit = "NET_BP_FIXED_UNIT_NOTIONAL"

// ME14Cell identifies one version-frozen strategy/baseline, asset profile and state.
// Cells are not pooled across assets or assigned a permanent rank.
type ME14Cell struct {
	Strategy, Family, StrategyVersion, Baseline, BaselineVersion, Asset, ProfileVersion, MarketState string
}
type ME14Expected struct {
	PairID, SampleID string
	Cell             ME14Cell
	Start, End       time.Time
}
type ME14Plan struct {
	Scope, Source, DatasetVersion, ExperimentVersion, StateVersion, Unit string
	FrozenAt, Cutoff                                                     time.Time
	MinSamples                                                           int
	Expected                                                             []ME14Expected
}

// Each leg is independently bound to the same frozen sample and window.
// Net already includes the separately reported adverse Cost in the same unit.
type ME14Leg struct {
	ID, Version, Asset, SampleID, Unit string
	Start, End, AvailableAt            time.Time
	Net, Cost                          float64
}
type ME14Pair struct {
	PairID, Scope, Source, DatasetVersion, ExperimentVersion, StateVersion, EvidenceID string
	// An asserted synthetic evidence pointer is not independent KTB or real E0.
	AssertedKTB, AssertedE0 string
	Known                   bool
	Candidate, Baseline     ME14Leg
}
type ME14Stats struct {
	Cell                                                                            ME14Cell
	Expected, Count, MissingCount, UnknownCount, NegativeCount, ZeroDifferenceCount int
	CandidateCost, BaselineCost, MeanDifference                                     float64
	SameSampleComparison, MeanKnown, MinimumMet                                     bool
	Status                                                                          string
	ActualKTBVerified, RealE0Verified                                               bool // false in this synthetic-only adapter
}
type ME14Report struct {
	Status, Scope, Source, DatasetVersion, ExperimentVersion, StateVersion, Unit string
	Expected, Valid, Missing, Unknown, MinSamples                                int
	Cells                                                                        []ME14Stats
	ActualVerified                                                               bool
}

func me14ID(x string) bool {
	return len(x) > 0 && len(x) <= 128 && utf8.ValidString(x) && strings.TrimSpace(x) == x && strings.IndexFunc(x, unicode.IsControl) < 0
}
func me14UTC(t time.Time) bool {
	return !t.IsZero() && t.Location() == time.UTC && time.Unix(0, t.UnixNano()).UTC().Equal(t)
}
func me14Finite(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }
func me14Float(x *big.Rat) (float64, error) {
	v, _ := x.Float64()
	if !me14Finite(v) || (v == 0 && x.Sign() != 0) {
		return 0, fmt.Errorf("ME14 arithmetic not representable")
	}
	return v, nil
}
func me14CellOK(c ME14Cell) bool {
	// Equal strategy and version identify the same policy, not a comparator.
	if c.Strategy == c.Baseline && c.StrategyVersion == c.BaselineVersion {
		return false
	}
	for _, v := range []string{c.Strategy, c.Family, c.StrategyVersion, c.Baseline, c.BaselineVersion, c.Asset, c.ProfileVersion, c.MarketState} {
		if !me14ID(v) {
			return false
		}
	}
	return true
}
func me14CellLess(a, b ME14Cell) bool {
	x := [8]string{a.Strategy, a.Family, a.StrategyVersion, a.Baseline, a.BaselineVersion, a.Asset, a.ProfileVersion, a.MarketState}
	y := [8]string{b.Strategy, b.Family, b.StrategyVersion, b.Baseline, b.BaselineVersion, b.Asset, b.ProfileVersion, b.MarketState}
	for i := range x {
		if x[i] != y[i] {
			return x[i] < y[i]
		}
	}
	return false
}

type me14Accum struct {
	stats        ME14Stats
	diff, cc, bc big.Rat
}

// BuildME14Matrix is a bounded immutable aggregation of frozen synthetic
// comparison metadata. Every expected pair is declared before its window.
// No mixed versions, conflicting evidence, overlapping samples for the same
// strategy/asset, future receipt, unpaired outcomes or cross-asset inference.
// Missing/unknown do not contribute. Means are observed matched pairs only,
// never verified performance or strategy promotion. Net and costs are not
// added/subtracted twice.
func BuildME14Matrix(p ME14Plan, rows []ME14Pair) (ME14Report, error) {
	fail := func(s string) (ME14Report, error) { return ME14Report{Status: "INVALID"}, fmt.Errorf("ME14: %s", s) }
	if p.Scope != ME14SyntheticScope || p.Unit != ME14Unit || !me14ID(p.Source) || !me14ID(p.DatasetVersion) || !me14ID(p.ExperimentVersion) || !me14ID(p.StateVersion) || !me14UTC(p.FrozenAt) || !me14UTC(p.Cutoff) || !p.FrozenAt.Before(p.Cutoff) || p.MinSamples <= 0 || p.MinSamples > ME14MaxPairs || len(p.Expected) == 0 || len(p.Expected) > ME14MaxPairs || len(rows) > len(p.Expected) {
		return fail("invalid frozen plan")
	}
	expected := make(map[string]ME14Expected, len(p.Expected))
	// Do not compare one strategy across mixed versions/families or one asset
	// across mixed profile revisions. Overlap check spans state bins so state
	// reassignment cannot multiply the same strategy+asset opportunity.
	sv := map[string][2]string{}
	pv := map[string]string{}
	bv := map[string]string{}
	groups := map[[2]string][]ME14Expected{}
	cells := map[ME14Cell]*me14Accum{}
	pairSamples := map[[3]string]bool{}
	for _, x := range p.Expected {
		c := x.Cell
		if !me14ID(x.PairID) || !me14ID(x.SampleID) || !me14CellOK(c) || !me14UTC(x.Start) || !me14UTC(x.End) || x.Start.Before(p.FrozenAt) || !x.Start.Before(x.End) || x.End.After(p.Cutoff) {
			return fail("bad expected pair window or identity")
		}
		if _, ok := expected[x.PairID]; ok {
			return fail("duplicate pair ID")
		}
		if old, ok := sv[c.Strategy]; ok && old != [2]string{c.Family, c.StrategyVersion} {
			return fail("mixed strategy version/family")
		}
		if old, ok := pv[c.Asset]; ok && old != c.ProfileVersion {
			return fail("mixed asset profile version")
		}
		if old, ok := bv[c.Baseline]; ok && old != c.BaselineVersion {
			return fail("mixed baseline version")
		}
		sv[c.Strategy] = [2]string{c.Family, c.StrategyVersion}
		pv[c.Asset] = c.ProfileVersion
		bv[c.Baseline] = c.BaselineVersion
		sample := [3]string{c.Strategy, c.Asset, x.SampleID}
		if pairSamples[sample] {
			return fail("sample reused for strategy/asset")
		}
		pairSamples[sample] = true
		expected[x.PairID] = x
		k := [2]string{c.Strategy, c.Asset}
		groups[k] = append(groups[k], x)
		a := cells[c]
		if a == nil {
			a = &me14Accum{stats: ME14Stats{Cell: c, Status: "UNKNOWN"}}
			cells[c] = a
		}
		a.stats.Expected++
	}
	for _, g := range groups {
		sort.Slice(g, func(i, j int) bool { return g[i].Start.Before(g[j].Start) })
		for i := 1; i < len(g); i++ {
			if g[i].Start.Before(g[i-1].End) {
				return fail("overlapping strategy/asset windows")
			}
		}
	}
	seen := map[string]bool{}
	evidence := map[string]bool{}
	for _, r := range rows {
		x, ok := expected[r.PairID]
		if !ok || seen[r.PairID] || r.Scope != p.Scope || r.Source != p.Source || r.DatasetVersion != p.DatasetVersion || r.ExperimentVersion != p.ExperimentVersion || r.StateVersion != p.StateVersion {
			return fail("pair scope or duplicate mismatch")
		}
		seen[r.PairID] = true
		a := cells[x.Cell]
		c := x.Cell
		if !r.Known {
			if r.Candidate != (ME14Leg{}) || r.Baseline != (ME14Leg{}) || r.EvidenceID != "" || r.AssertedKTB != "" || r.AssertedE0 != "" {
				return fail("unknown pair has payload")
			}
			a.stats.UnknownCount++
			continue
		}
		if !me14ID(r.EvidenceID) || evidence[r.EvidenceID] {
			return fail("missing/reused evidence")
		}
		evidence[r.EvidenceID] = true
		for _, v := range []string{r.AssertedKTB, r.AssertedE0} {
			if v != "" && !me14ID(v) {
				return fail("invalid asserted evidence ID")
			}
		}
		check := func(l ME14Leg, id, version string) bool {
			return l.ID == id && l.Version == version && l.Asset == c.Asset && l.SampleID == x.SampleID && l.Unit == p.Unit && me14UTC(l.Start) && me14UTC(l.End) && l.Start.Equal(x.Start) && l.End.Equal(x.End) && me14UTC(l.AvailableAt) && !l.AvailableAt.Before(l.End) && !l.AvailableAt.After(p.Cutoff) && me14Finite(l.Net) && me14Finite(l.Cost) && l.Cost >= 0
		}
		if !check(r.Candidate, c.Strategy, c.StrategyVersion) || !check(r.Baseline, c.Baseline, c.BaselineVersion) {
			return fail("unpaired identity/window/unit or invalid/future outcome")
		}
		var d, v big.Rat
		d.SetFloat64(r.Candidate.Net)
		d.Sub(&d, v.SetFloat64(r.Baseline.Net))
		a.diff.Add(&a.diff, &d)
		a.cc.Add(&a.cc, v.SetFloat64(r.Candidate.Cost))
		a.bc.Add(&a.bc, v.SetFloat64(r.Baseline.Cost))
		a.stats.Count++
		if d.Sign() < 0 {
			a.stats.NegativeCount++
		} else if d.Sign() == 0 {
			a.stats.ZeroDifferenceCount++
		}
	}
	out := ME14Report{Status: "SYNTHETIC_CONDITIONAL_EVIDENCE_ONLY", Scope: p.Scope, Source: p.Source, DatasetVersion: p.DatasetVersion, ExperimentVersion: p.ExperimentVersion, StateVersion: p.StateVersion, Unit: p.Unit, Expected: len(expected), MinSamples: p.MinSamples}
	keys := make([]ME14Cell, 0, len(cells))
	for c := range cells {
		keys = append(keys, c)
	}
	sort.Slice(keys, func(i, j int) bool { return me14CellLess(keys[i], keys[j]) })
	for _, c := range keys {
		a := cells[c]
		s := a.stats
		s.MissingCount = s.Expected - s.Count - s.UnknownCount
		out.Valid += s.Count
		out.Unknown += s.UnknownCount
		out.Missing += s.MissingCount
		if s.Count > 0 {
			z := new(big.Rat).Quo(&a.diff, big.NewRat(int64(s.Count), 1))
			var e error
			s.MeanDifference, e = me14Float(z)
			if e != nil {
				return fail(e.Error())
			}
			s.CandidateCost, e = me14Float(&a.cc)
			if e != nil {
				return fail(e.Error())
			}
			s.BaselineCost, e = me14Float(&a.bc)
			if e != nil {
				return fail(e.Error())
			}
			s.MeanKnown = true
			s.SameSampleComparison = true
		}
		s.MinimumMet = s.Count >= p.MinSamples
		if s.MinimumMet {
			s.Status = "SUFFICIENT_SYNTHETIC_MATCHED_ONLY"
		} else {
			s.Status = "UNKNOWN_INSUFFICIENT_MATCHED_PAIRS"
		}
		out.Cells = append(out.Cells, s)
	}
	return out, nil
}
