package historical

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"strings"
	"unicode"
	"unicode/utf8"
)

const MMMaxGroups = 64
const MMMaxSamples = 4096

func mmToken(s string) bool {
	return s != "" && len(s) <= 128 && utf8.ValidString(s) && strings.TrimSpace(s) == s && strings.IndexFunc(s, unicode.IsControl) < 0
}
func mmFinite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

type Sample struct {
	Group         string
	Value, Weight float64
}

func (s Sample) IsValid() bool {
	return mmToken(s.Group) && mmFinite(s.Value) && mmFinite(s.Weight) && s.Weight >= 0
}
func mmWeighted(samples []Sample) (*big.Rat, error) {
	if len(samples) > MMMaxSamples {
		return nil, fmt.Errorf("sample budget")
	}
	sum, weight := new(big.Rat), new(big.Rat)
	for _, s := range samples {
		if !s.IsValid() {
			return nil, fmt.Errorf("invalid sample")
		}
		w := new(big.Rat).SetFloat64(s.Weight)
		sum.Add(sum, new(big.Rat).Mul(new(big.Rat).SetFloat64(s.Value), w))
		weight.Add(weight, w)
	}
	if weight.Sign() == 0 {
		return nil, fmt.Errorf("unknown zero effective weight")
	}
	return sum.Quo(sum, weight), nil
}

// Legacy float APIs cannot distinguish nonzero exact values rounded to zero.
func mmLegacyFloat(r *big.Rat) (float64, error) {
	v, _ := r.Float64()
	if !mmFinite(v) || v == 0 && r.Sign() != 0 {
		return 0, fmt.Errorf("legacy mean not representable as nonzero float64")
	}
	return v, nil
}

// Legacy weighted mean, not observation-count micro average unless all weights=1.
func MicroAverage(samples []Sample) (float64, error) {
	r, e := mmWeighted(samples)
	if e != nil {
		return 0, e
	}
	return mmLegacyFloat(r)
}

// Legacy weighted per-group means followed by equal group weights. Missing or
// zero-weight groups are undefined, never fabricated as zero.
func MacroAverage(samples []Sample, groups []string) (float64, error) {
	if len(groups) < 1 || len(groups) > MMMaxGroups || len(samples) > MMMaxSamples {
		return 0, fmt.Errorf("group or sample budget")
	}
	by := map[string][]Sample{}
	for _, g := range groups {
		if !mmToken(g) {
			return 0, fmt.Errorf("invalid group")
		}
		if _, ok := by[g]; ok {
			return 0, fmt.Errorf("duplicate group")
		}
		by[g] = nil
	}
	for _, s := range samples {
		if !s.IsValid() {
			return 0, fmt.Errorf("invalid sample")
		}
		if _, ok := by[s.Group]; !ok {
			return 0, fmt.Errorf("unexpected group")
		}
		by[s.Group] = append(by[s.Group], s)
	}
	sum := new(big.Rat)
	for _, g := range groups {
		v, e := mmWeighted(by[g])
		if e != nil {
			return 0, e
		}
		sum.Add(sum, v)
	}
	return mmLegacyFloat(sum.Quo(sum, big.NewRat(int64(len(groups)), 1)))
}

type MMGroup struct {
	ID      string
	Samples []string
}
type MMPlan struct {
	Scope, Dataset, Version, Unit, Metric string
	Groups                                []MMGroup
}
type MMObservation struct {
	Group, ID, PlanSHA string
	Known              bool
	Value              float64
}
type MMGroupReport struct {
	ID, Status, ObservedMean string
	Expected, Known, Missing int
}
type MMReport struct {
	PlanSHA, Unit, Metric, Status, MicroObservedMean, MacroDefinedGroupMean, CompleteMicroMean, CompleteMacroMean                             string
	ExpectedGroups, DefinedGroups, EmptyGroups, IncompleteGroups, Expected, Known, Missing, MicroObservedDenominator, MacroDefinedDenominator int
	Groups                                                                                                                                    []MMGroupReport
	ActualVerified, TradingPermitted                                                                                                          bool
}

func MMPlanSHA(p MMPlan) string {
	if p.Scope != "SYNTHETIC_ENGINEERING" || !mmToken(p.Dataset) || !mmToken(p.Version) || !mmToken(p.Unit) || !mmToken(p.Metric) || len(p.Groups) < 1 || len(p.Groups) > MMMaxGroups {
		return ""
	}
	groups := map[string]bool{}
	seen := map[string]bool{}
	n := 0
	for _, g := range p.Groups {
		if !mmToken(g.ID) || groups[g.ID] || len(g.Samples) > MMMaxSamples-n {
			return ""
		}
		groups[g.ID] = true
		n += len(g.Samples)
		for _, id := range g.Samples {
			if !mmToken(id) || seen[id] {
				return ""
			}
			seen[id] = true
		}
	}
	b, e := json.Marshal(p)
	if e != nil {
		return ""
	}
	h := sha256.Sum256(append([]byte("MM-plan-v1\x00"), b...))
	return hex.EncodeToString(h[:])
}

// Compare exact rational values of supplied binary64 samples. Micro counts
// each observed sample once. The observed macro includes only fully observed,
// nonempty groups, equally weighted. Full macro undefined if any group is
// empty or incomplete; all partial estimates explicitly retain denominators.
func MMCompare(p MMPlan, obs []MMObservation) (MMReport, error) {
	var z MMReport
	bad := func() (MMReport, error) { return z, fmt.Errorf("invalid frozen micro/macro census") }
	sha := MMPlanSHA(p)
	if sha == "" || len(obs) > MMMaxSamples {
		return bad()
	}
	expected := map[string]string{}
	for _, g := range p.Groups {
		for _, id := range g.Samples {
			expected[id] = g.ID
		}
	}
	by := map[string]MMObservation{}
	for _, o := range obs {
		if !mmToken(o.ID) || !mmToken(o.Group) || expected[o.ID] != o.Group || o.PlanSHA != sha || !mmFinite(o.Value) || (!o.Known && o.Value != 0) {
			return bad()
		}
		if _, ok := by[o.ID]; ok {
			return bad()
		}
		by[o.ID] = o
	}
	r := MMReport{PlanSHA: sha, Unit: p.Unit, Metric: p.Metric, Status: "PARTIAL_OR_UNDEFINED_SYNTHETIC_SUMMARY", ExpectedGroups: len(p.Groups), Expected: len(expected)}
	micro, macro := new(big.Rat), new(big.Rat)
	for _, g := range p.Groups {
		q := MMGroupReport{ID: g.ID, Expected: len(g.Samples), Status: "EMPTY_UNDEFINED"}
		sum := new(big.Rat)
		for _, id := range g.Samples {
			v, ok := by[id]
			if !ok || !v.Known {
				q.Missing++
				continue
			}
			q.Known++
			sum.Add(sum, new(big.Rat).SetFloat64(v.Value))
		}
		r.Known += q.Known
		r.Missing += q.Missing
		micro.Add(micro, sum)
		if q.Known > 0 {
			mean := new(big.Rat).Quo(sum, big.NewRat(int64(q.Known), 1))
			q.ObservedMean = mean.RatString()
			if q.Missing == 0 {
				q.Status = "COMPLETE"
				r.DefinedGroups++
				macro.Add(macro, mean)
			}
		}
		if q.Expected == 0 {
			r.EmptyGroups++
		} else if q.Missing > 0 {
			r.IncompleteGroups++
			q.Status = "INCOMPLETE"
		}
		r.Groups = append(r.Groups, q)
	}
	r.MicroObservedDenominator = r.Known
	r.MacroDefinedDenominator = r.DefinedGroups
	if r.Known > 0 {
		r.MicroObservedMean = micro.Quo(micro, big.NewRat(int64(r.Known), 1)).RatString()
	}
	if r.DefinedGroups > 0 {
		r.MacroDefinedGroupMean = macro.Quo(macro, big.NewRat(int64(r.DefinedGroups), 1)).RatString()
	}
	if r.Expected > 0 && r.Missing == 0 {
		r.CompleteMicroMean = r.MicroObservedMean
	}
	if r.DefinedGroups == r.ExpectedGroups {
		r.CompleteMacroMean = r.MacroDefinedGroupMean
		r.Status = "COMPLETE_SYNTHETIC_SUMMARY"
	}
	return r, nil
}
