package historical

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

const researchMissingMaxVars = 128
const researchMissingMaxSamples = 65536
const researchMissingMaxWork = 4000000

type MissingnessMatrix struct {
	Variables                                          []string
	MissingCount, ObservedCount                        map[string]int
	PairMissing, PairEffectiveDenom, PairExpectedDenom map[[2]string]int
	TotalSamples                                       int
	Unit, Status                                       string
}

func researchMissingToken(s string) bool {
	return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s && !strings.ContainsAny(s, "\x00\r\n\t")
}

// Legacy index-aligned census: NaN exclusively denotes missing; infinity
// invalid. No imputation, inferred time identity or sampling uncertainty.
// Explicit zero counts include diagonals; pair expected denominator is all
// rows, effective denominator is jointly observed rows.
func CalculateMissingness(data map[string][]float64) (MissingnessMatrix, error) {
	bad := func() (MissingnessMatrix, error) {
		return MissingnessMatrix{}, fmt.Errorf("invalid bounded missingness data")
	}
	if len(data) == 0 || len(data) > researchMissingMaxVars {
		return bad()
	}
	vars := make([]string, 0, len(data))
	n := -1
	for name, v := range data {
		if !researchMissingToken(name) || len(v) > researchMissingMaxSamples {
			return bad()
		}
		if n < 0 {
			n = len(v)
		}
		if len(v) != n {
			return bad()
		}
		vars = append(vars, name)
	}
	if n > 0 && len(vars)*len(vars) > researchMissingMaxWork/n {
		return bad()
	}
	sort.Strings(vars)
	r := MissingnessMatrix{Variables: vars, MissingCount: map[string]int{}, ObservedCount: map[string]int{}, PairMissing: map[[2]string]int{}, PairEffectiveDenom: map[[2]string]int{}, PairExpectedDenom: map[[2]string]int{}, TotalSamples: n, Unit: "ROW_COUNT", Status: "DESCRIPTIVE_CENSUS"}
	if n == 0 {
		r.Status = "UNKNOWN_EMPTY_WINDOW"
	}
	for i, x := range vars {
		r.MissingCount[x] = 0
		r.ObservedCount[x] = 0
		for j := i; j < len(vars); j++ {
			k := [2]string{x, vars[j]}
			r.PairMissing[k] = 0
			r.PairEffectiveDenom[k] = 0
			r.PairExpectedDenom[k] = n
		}
	}
	miss := make([]bool, len(vars))
	for row := 0; row < n; row++ {
		for i, x := range vars {
			v := data[x][row]
			if math.IsInf(v, 0) {
				return bad()
			}
			miss[i] = math.IsNaN(v)
			if miss[i] {
				r.MissingCount[x]++
			} else {
				r.ObservedCount[x]++
			}
		}
		for i, x := range vars {
			for j := i; j < len(vars); j++ {
				k := [2]string{x, vars[j]}
				if miss[i] && miss[j] {
					r.PairMissing[k]++
				}
				if !miss[i] && !miss[j] {
					r.PairEffectiveDenom[k]++
				}
			}
		}
	}
	return r, nil
}

type ResearchMissingWindow struct {
	ID         string
	Start, End int
}
type ResearchMissingPlan struct {
	Scope, Dataset, Version, TimeUnit string
	FrozenAt, FirstTime, Step         int64
	Count                             int
	Units                             map[string]string
	Windows                           []ResearchMissingWindow
}
type ResearchMissingWindowReport struct {
	Window                  ResearchMissingWindow
	StartAt, EndExclusiveAt int64
	Matrix                  MissingnessMatrix
}
type ResearchMissingReport struct {
	Plan           ResearchMissingPlan
	Windows        []ResearchMissingWindowReport
	ActualVerified bool
	Uncertainty    string
}

// Caller-frozen retrospective aligned UTC lattice and disjoint windows.
// Timestamps are declared, not authenticated; no future-prediction claim.
func AuditResearchMissingness(p ResearchMissingPlan, data map[string][]float64) (ResearchMissingReport, error) {
	bad := func() (ResearchMissingReport, error) {
		return ResearchMissingReport{}, fmt.Errorf("invalid frozen missingness window plan")
	}
	if p.Scope != "SYNTHETIC_OFFLINE" || p.TimeUnit != "UTC-ms" || !researchMissingToken(p.Dataset) || !researchMissingToken(p.Version) || p.FrozenAt < 0 || p.FirstTime <= p.FrozenAt || p.Step <= 0 || p.Count < 1 || p.Count > researchMissingMaxSamples || int64(p.Count) > (math.MaxInt64-p.FirstTime)/p.Step || len(p.Units) == 0 || len(p.Units) > researchMissingMaxVars || len(data) != len(p.Units) || len(p.Windows) == 0 || len(p.Windows) > 256 {
		return bad()
	}
	if len(data)*len(data) > researchMissingMaxWork/p.Count {
		return bad()
	}
	units := map[string]string{}
	for name, unit := range p.Units {
		if !researchMissingToken(name) || !researchMissingToken(unit) || len(data[name]) != p.Count {
			return bad()
		}
		units[name] = unit
	}
	for name, values := range data {
		if _, ok := units[name]; !ok {
			return bad()
		}
		for _, v := range values {
			if math.IsInf(v, 0) {
				return bad()
			}
		}
	}
	r := ResearchMissingReport{Plan: p, Uncertainty: "NO_INFERENTIAL_ERROR_ESTIMATE"}
	r.Plan.Units = units
	r.Plan.Windows = append([]ResearchMissingWindow(nil), p.Windows...)
	prev := 0
	ids := map[string]bool{}
	for _, w := range p.Windows {
		if !researchMissingToken(w.ID) || ids[w.ID] || w.Start < prev || w.End <= w.Start || w.End > p.Count {
			return bad()
		}
		ids[w.ID] = true
		prev = w.End
		sub := map[string][]float64{}
		for name := range units {
			sub[name] = data[name][w.Start:w.End]
		}
		m, e := CalculateMissingness(sub)
		if e != nil {
			return bad()
		}
		r.Windows = append(r.Windows, ResearchMissingWindowReport{w, p.FirstTime + int64(w.Start)*p.Step, p.FirstTime + int64(w.End)*p.Step, m})
	}
	return r, nil
}
