package strategy

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// KILDIV02 summarizes caller-supplied matched correlation evidence; it never
// estimates correlations, or pools/averages regimes. All sources are synthetic
// or frozen development manifests, not independently authenticated.
const KILDIV02MaxCells = 4096
const KILDIV02MaxSupport = 1000000

type KILDIV02Identity struct {
	Scope, Dataset, Version, Source string
	Horizon                         int64
}
type KILDIV02Key struct{ FactorA, FactorB, Group, Regime string } // A < B, POOLED reserved
type KILDIV02CellPlan struct {
	Key                         KILDIV02Key
	SupportManifest, SampleKind string // TIME_SERIES or CROSS_SECTION
	Start, End                  int64  // frozen sample window; availability of labels requires End+Horizon
	Expected, Minimum, Assets   int
}
type KILDIV02Plan struct {
	Identity         KILDIV02Identity
	FrozenAt, Cutoff int64
	Cells            []KILDIV02CellPlan
}
type KILDIV02Evidence struct {
	Identity                     KILDIV02Identity
	Cell                         KILDIV02CellPlan // exact plan/manifest binding
	AvailableAt                  int64
	Observed                     int
	ObservedAssetIDs             []string // single CROSS_SECTION: one distinct asset per matched observation
	VarianceOK, CorrelationKnown bool
	SignedCorrelation            float64
}
type KILDIV02CellResult struct {
	Cell             KILDIV02CellPlan
	Status           string
	Observed         int
	Known            bool
	Signed, Absolute float64
}
type KILDIV02GroupResult struct {
	FactorA, FactorB, Group                          string
	PlannedRegimes, SupportedRegimes, UnknownRegimes int
	SignReversal, SignReversalKnown                  bool
	SignReversalStatus                               string
	WorstKnown                                       bool
	WorstRegime                                      string
	WorstAbsolute, WorstSigned                       float64
	PooledKnown                                      bool
	PooledSigned, PooledAbsolute                     float64
}
type KILDIV02Report struct {
	Identity                           KILDIV02Identity
	FrozenAt, Cutoff                   int64
	Expected, Received, Known, Unknown int
	Cells                              []KILDIV02CellResult
	Groups                             []KILDIV02GroupResult
	PoolingStatus                      string
}

func KILDIV02Token(v string) bool { return len(v) > 0 && len(v) <= 128 && strings.TrimSpace(v) == v }
func KILDIV02Less(a, b KILDIV02Key) bool {
	if a.FactorA != b.FactorA {
		return a.FactorA < b.FactorA
	}
	if a.FactorB != b.FactorB {
		return a.FactorB < b.FactorB
	}
	if a.Group != b.Group {
		return a.Group < b.Group
	}
	return a.Regime < b.Regime
}
func KILDIV02Summarize(p KILDIV02Plan, evidence []KILDIV02Evidence) (KILDIV02Report, error) {
	var z KILDIV02Report
	id := p.Identity
	if (id.Scope != "SYNTHETIC" && id.Scope != "OFFLINE_DEVELOPMENT") || !KILDIV02Token(id.Dataset) || !KILDIV02Token(id.Version) || !KILDIV02Token(id.Source) || id.Horizon <= 0 || p.FrozenAt < 0 || p.Cutoff <= p.FrozenAt || len(p.Cells) == 0 || len(p.Cells) > KILDIV02MaxCells || len(evidence) > len(p.Cells) {
		return z, fmt.Errorf("invalid DIV02 frozen protocol")
	}
	planned := map[KILDIV02Key]KILDIV02CellPlan{}
	groups := map[[3]string]bool{}
	for _, c := range p.Cells {
		k := c.Key
		if !KILDIV02Token(k.FactorA) || !KILDIV02Token(k.FactorB) || k.FactorA >= k.FactorB || !KILDIV02Token(k.Group) || !KILDIV02Token(k.Regime) || !KILDIV02Token(c.SupportManifest) || (c.SampleKind != "TIME_SERIES" && c.SampleKind != "CROSS_SECTION") || c.Start < p.FrozenAt || c.End <= c.Start || c.End > p.Cutoff || id.Horizon > p.Cutoff-c.End || c.Expected < 0 || c.Expected > KILDIV02MaxSupport || c.Minimum < 3 || c.Minimum > KILDIV02MaxSupport || c.Assets <= 0 || c.Assets > KILDIV02MaxSupport || (c.SampleKind == "CROSS_SECTION" && c.Expected > c.Assets) {
			return z, fmt.Errorf("invalid DIV02 cell")
		}
		if _, ok := planned[k]; ok {
			return z, fmt.Errorf("duplicate planned cell")
		}
		planned[k] = c
		if k.Regime != "POOLED" {
			groups[[3]string{k.FactorA, k.FactorB, k.Group}] = true
		}
	}
	by := map[KILDIV02Key]KILDIV02Evidence{}
	assetWork := 0
	for _, e := range evidence {
		k := e.Cell.Key
		c, ok := planned[k]
		if !ok || e.Identity != id || e.Cell != c || e.AvailableAt < c.End+id.Horizon {
			return z, fmt.Errorf("mismatched cell/evidence or label availability")
		}
		if _, ok := by[k]; ok {
			return z, fmt.Errorf("duplicate evidence")
		}
		by[k] = e
		if e.AvailableAt <= p.Cutoff {
			if len(e.ObservedAssetIDs) > KILDIV02MaxSupport-assetWork {
				return z, fmt.Errorf("asset evidence work cap exceeded")
			}
			assetWork += len(e.ObservedAssetIDs)
			if c.SampleKind == "CROSS_SECTION" {
				if e.Observed > c.Assets || len(e.ObservedAssetIDs) != e.Observed {
					return z, fmt.Errorf("cross section requires one distinct asset per observed row")
				}
				assetSeen := map[string]bool{}
				for _, a := range e.ObservedAssetIDs {
					if !KILDIV02Token(a) || assetSeen[a] {
						return z, fmt.Errorf("invalid or duplicate observed asset")
					}
					assetSeen[a] = true
				}
			} else if len(e.ObservedAssetIDs) != 0 {
				return z, fmt.Errorf("asset list not single cross section")
			}
			if e.Observed < 0 || e.Observed > c.Expected || math.IsNaN(e.SignedCorrelation) || math.IsInf(e.SignedCorrelation, 0) || math.Abs(e.SignedCorrelation) > 1 || (!e.CorrelationKnown && e.SignedCorrelation != 0) {
				return z, fmt.Errorf("invalid observed correlation evidence")
			}
		}
	}
	cells := append([]KILDIV02CellPlan(nil), p.Cells...)
	sort.Slice(cells, func(i, j int) bool { return KILDIV02Less(cells[i].Key, cells[j].Key) })
	r := KILDIV02Report{Identity: id, FrozenAt: p.FrozenAt, Cutoff: p.Cutoff, Expected: len(cells), Received: len(evidence), PoolingStatus: "NO_POOLED_ESTIMATE_OR_INDEPENDENCE_INFERENCE"}
	type KILDIV02Accumulator struct {
		G        KILDIV02GroupResult
		Pos, Neg bool
	}
	acc := map[[3]string]*KILDIV02Accumulator{}
	for _, c := range cells {
		k := c.Key
		gk := [3]string{k.FactorA, k.FactorB, k.Group}
		if !groups[gk] {
			return z, fmt.Errorf("pooled-only group")
		}
		a := acc[gk]
		if a == nil {
			a = &KILDIV02Accumulator{G: KILDIV02GroupResult{FactorA: k.FactorA, FactorB: k.FactorB, Group: k.Group}}
			acc[gk] = a
		}
		q := KILDIV02CellResult{Cell: c, Status: "UNKNOWN_MISSING"}
		if e, ok := by[k]; ok {
			if e.AvailableAt > p.Cutoff {
				q.Status = "UNKNOWN_LATE"
			} else {
				q.Observed = e.Observed
				if c.SampleKind == "CROSS_SECTION" && (c.Assets < 3 || len(e.ObservedAssetIDs) < 3) {
					q.Status = "UNKNOWN_DEGENERATE_CROSS_SECTION"
				} else if e.Observed < c.Minimum {
					q.Status = "UNKNOWN_LOW_SUPPORT"
				} else if !e.VarianceOK {
					q.Status = "UNKNOWN_LOW_VARIANCE"
				} else if !e.CorrelationKnown {
					q.Status = "UNKNOWN_NO_COEFFICIENT"
				} else {
					q.Status = "SUPPLIED_MATCHED_COEFFICIENT"
					q.Known = true
					q.Signed = e.SignedCorrelation
					q.Absolute = math.Abs(q.Signed)
				}
			}
		}
		if q.Known {
			r.Known++
		} else {
			r.Unknown++
		}
		if k.Regime == "POOLED" {
			a.G.PooledKnown = q.Known
			a.G.PooledSigned = q.Signed
			a.G.PooledAbsolute = q.Absolute
		} else {
			a.G.PlannedRegimes++
			if q.Known {
				a.G.SupportedRegimes++
				a.Pos = a.Pos || q.Signed > 0
				a.Neg = a.Neg || q.Signed < 0
				if !a.G.WorstKnown || q.Absolute > a.G.WorstAbsolute {
					a.G.WorstKnown = true
					a.G.WorstRegime = k.Regime
					a.G.WorstAbsolute = q.Absolute
					a.G.WorstSigned = q.Signed
				}
			} else {
				a.G.UnknownRegimes++
			}
		}
		r.Cells = append(r.Cells, q)
	}
	keys := make([][3]string, 0, len(acc))
	for k := range acc {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		a, b := keys[i], keys[j]
		for k := range a {
			if a[k] != b[k] {
				return a[k] < b[k]
			}
		}
		return false
	})
	for _, k := range keys {
		a := acc[k]
		a.G.SignReversal = a.Pos && a.Neg
		a.G.SignReversalKnown = a.G.SignReversal || a.G.UnknownRegimes == 0
		if a.G.SignReversal {
			a.G.SignReversalStatus = "OBSERVED_SUPPORTED_REVERSAL"
		} else if a.G.SignReversalKnown {
			a.G.SignReversalStatus = "COMPLETE_NO_REVERSAL"
		} else {
			a.G.SignReversalStatus = "UNKNOWN_INCOMPLETE_REGIMES"
		}
		r.Groups = append(r.Groups, a.G)
	}
	return r, nil
}
