package strategy

import (
	"errors"
	"math"
	"math/big"
	"sort"
	"strings"
	"time"
)

const KILFE03MaxAssets = 4096

type KILFE03Plan struct {
	Cohort, DatasetVersion, FactorVersion string
	FrozenAt, Cutoff                      time.Time
	EligibleAssets                        []string
	ScaleConvention                       string
}
type KILFE03Input struct {
	ID, Cohort, DatasetVersion, FactorVersion string
	Known                                     bool
	Value                                     float64
	AvailableAt                               time.Time
}
type KILFE03Output struct {
	ID, Status                   string
	Rank, Percentile, Normalized float64
	RankKnown, NormalizedKnown   bool
}
type KILFE03Result struct {
	Cohort, DatasetVersion, FactorVersion, Status, ScaleConvention, PercentileConvention string
	Eligible, Valid, Missing                                                             int
	ExactMedian, ExactMAD                                                                string
	Outputs                                                                              []KILFE03Output
	FullCohort, DispersionKnown                                                          bool
}

func KILFE03id(s string) bool {
	return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s && !strings.ContainsAny(s, "\x00\n\r\t")
}
func KILFE03utc(t time.Time) bool {
	return !t.IsZero() && t.Location() == time.UTC && t.UnixNano() >= 0 && time.Unix(0, t.UnixNano()).UTC().Equal(t)
}
func KILFE03finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
func KILFE03median(v []*big.Rat) *big.Rat {
	m := new(big.Rat).Set(v[len(v)/2])
	if len(v)%2 == 0 {
		m.Add(m, v[len(v)/2-1])
		m.Quo(m, big.NewRat(2, 1))
	}
	return m
}

// Transform only the frozen caller-eligible cross-section. Rank order is
// ascending (1=smallest); ties share average rank. Percentile=100*(rank-1)/(valid-1),
// singleton display=0. Partial cohort ranks are explicit observed-subset
// diagnostics, not comparable full-cohort values; normalized is UNKNOWN
// until the full eligible cohort is known and MAD positive. Missing rows
// remain visible, never ranked or zero-filled. Output keeps supplied row
// order then appends omitted members in caller plan order.
func KILFE03TransformFactors(p KILFE03Plan, inputs []KILFE03Input) (KILFE03Result, error) {
	bad := func() (KILFE03Result, error) {
		return KILFE03Result{Status: "INVALID"}, errors.New("invalid frozen KILFE03 cross section")
	}
	n := len(p.EligibleAssets)
	if !KILFE03id(p.Cohort) || !KILFE03id(p.DatasetVersion) || !KILFE03id(p.FactorVersion) || !KILFE03utc(p.FrozenAt) || !KILFE03utc(p.Cutoff) || p.FrozenAt.After(p.Cutoff) || n < 1 || n > KILFE03MaxAssets || len(inputs) > n || (p.ScaleConvention != "RAW_MAD" && p.ScaleConvention != "NORMAL_CONSISTENCY_1_4826") {
		return bad()
	}
	allowed := map[string]bool{}
	for _, s := range p.EligibleAssets {
		if !KILFE03id(s) || allowed[s] {
			return bad()
		}
		allowed[s] = true
	}
	r := KILFE03Result{Cohort: p.Cohort, DatasetVersion: p.DatasetVersion, FactorVersion: p.FactorVersion, Status: "UNKNOWN", Eligible: n, ScaleConvention: p.ScaleConvention, PercentileConvention: "100*(average_rank-1)/(valid-1); singleton=0; observed subset"}
	seen := map[string]bool{}
	vals := []*big.Rat{}
	indices := []int{}
	for _, v := range inputs {
		if !allowed[v.ID] || seen[v.ID] || v.Cohort != p.Cohort || v.DatasetVersion != p.DatasetVersion || v.FactorVersion != p.FactorVersion {
			return bad()
		}
		seen[v.ID] = true
		o := KILFE03Output{ID: v.ID, Status: "UNKNOWN_MISSING", Rank: math.NaN(), Percentile: math.NaN(), Normalized: math.NaN()}
		if !v.Known {
			if v.Value != 0 || !v.AvailableAt.IsZero() {
				return bad()
			}
		} else {
			if !KILFE03utc(v.AvailableAt) || v.AvailableAt.After(p.Cutoff) || !KILFE03finite(v.Value) {
				return bad()
			}
			o.Status = "UNKNOWN_DISPERSION"
			indices = append(indices, len(r.Outputs))
			vals = append(vals, new(big.Rat).SetFloat64(v.Value))
		}
		r.Outputs = append(r.Outputs, o)
	}
	for _, s := range p.EligibleAssets {
		if !seen[s] {
			r.Outputs = append(r.Outputs, KILFE03Output{ID: s, Status: "UNKNOWN_MISSING", Rank: math.NaN(), Percentile: math.NaN(), Normalized: math.NaN()})
		}
	}
	r.Valid = len(vals)
	r.Missing = n - r.Valid
	r.FullCohort = r.Valid == n
	if r.Valid == 0 {
		return r, nil
	}
	order := make([]int, r.Valid)
	for j := range order {
		order[j] = j
	}
	sort.Slice(order, func(i, j int) bool {
		c := vals[order[i]].Cmp(vals[order[j]])
		if c != 0 {
			return c < 0
		}
		return r.Outputs[indices[order[i]]].ID < r.Outputs[indices[order[j]]].ID
	})
	sorted := make([]*big.Rat, r.Valid)
	for j, k := range order {
		sorted[j] = vals[k]
	}
	med := KILFE03median(sorted)
	dev := make([]*big.Rat, r.Valid)
	for j, v := range vals {
		dev[j] = new(big.Rat).Abs(new(big.Rat).Sub(v, med))
	}
	sort.Slice(dev, func(i, j int) bool { return dev[i].Cmp(dev[j]) < 0 })
	mad := KILFE03median(dev)
	r.ExactMedian = med.RatString()
	r.ExactMAD = mad.RatString()
	r.DispersionKnown = r.FullCohort && r.Valid >= 2 && mad.Sign() > 0
	scale := new(big.Rat).Set(mad)
	if p.ScaleConvention == "NORMAL_CONSISTENCY_1_4826" {
		scale.Mul(scale, big.NewRat(7413, 5000))
	}
	for a := 0; a < r.Valid; {
		b := a + 1
		for b < r.Valid && sorted[b].Cmp(sorted[a]) == 0 {
			b++
		}
		rank := float64(a+1+b) / 2
		for j := a; j < b; j++ {
			k := order[j]
			o := &r.Outputs[indices[k]]
			o.Rank = rank
			o.RankKnown = true
			o.Percentile = 0
			if r.Valid > 1 {
				o.Percentile = 100 * (rank - 1) / float64(r.Valid-1)
			}
			if !r.FullCohort {
				o.Status = "UNKNOWN_INCOMPLETE_COHORT"
				continue
			}
			if r.DispersionKnown {
				v := new(big.Rat).Quo(new(big.Rat).Sub(vals[k], med), scale)
				o.Normalized, _ = v.Float64()
				if !KILFE03finite(o.Normalized) || (o.Normalized == 0 && v.Sign() != 0) {
					return bad()
				}
				o.NormalizedKnown = true
				o.Status = "OK"
			}
		}
		a = b
	}
	if r.DispersionKnown {
		r.Status = "COMPLETE_SYNTHETIC_TRANSFORM"
	} else if !r.FullCohort {
		r.Status = "UNKNOWN_INCOMPLETE_COHORT"
	} else {
		r.Status = "UNKNOWN_INSUFFICIENT_OR_ZERO_MAD"
	}
	return r, nil
}
