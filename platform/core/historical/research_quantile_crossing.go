package historical

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

const QCMaxRows = 256
const QCMaxLevels = 16

func qcToken(s string) bool {
	return s != "" && len(s) <= 128 && utf8.ValidString(s) && strings.TrimSpace(s) == s && strings.IndexFunc(s, unicode.IsControl) < 0
}
func qcFinite(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }

type Crossing struct {
	Index                                int
	LowQ, HighQ, LowPred, HighPred, Diff float64
}

func DetectQuantileCrossing(preds map[float64][]float64) []Crossing {
	if len(preds) < 2 || len(preds) > QCMaxLevels {
		return nil
	}
	levels := []float64{}
	n := -1
	for q, v := range preds {
		if !qcFinite(q) || q < 0 || q > 1 || len(v) < 1 || len(v) > QCMaxRows || n != -1 && len(v) != n {
			return nil
		}
		n = len(v)
		for _, x := range v {
			if !qcFinite(x) {
				return nil
			}
		}
		levels = append(levels, q)
	}
	sort.Float64s(levels)
	out := []Crossing{}
	for i := 0; i < n; i++ {
		for a, l := range levels {
			for _, h := range levels[a+1:] {
				x, y := preds[l][i], preds[h][i]
				if x > y {
					d := x - y
					if !qcFinite(d) {
						return nil
					}
					out = append(out, Crossing{i, l, h, x, y, d})
				}
			}
		}
	}
	return out
}

type QCPlan struct {
	Scope, Dataset, Version, Unit string
	LevelsPPM                     []int
	SampleIDs                     []string
}
type QCObservation struct {
	SampleID, PlanSHA string
	LevelPPM          int
	Known             bool
	Value             float64
}
type QCCrossing struct {
	SampleID               string
	Index, LowPPM, HighPPM int
	LowPred, HighPred      float64
	DiffExact              string
}
type QCRow struct {
	SampleID, Status                                                             string
	Expected, Known, Missing, ExpectedPairs, KnownPairs, MissingPairs, Crossings int
}
type QCReport struct {
	PlanSHA, Unit, Status, ObservedCrossingRate, ObservedMeanSeverity, ObservedMaxSeverity                                         string
	ExpectedRows, CompleteRows, ExpectedValues, KnownValues, MissingValues, ExpectedPairs, KnownPairs, MissingPairs, CrossingPairs int
	Rows                                                                                                                           []QCRow
	Crossings                                                                                                                      []QCCrossing
	ActualVerified, TradingPermitted                                                                                               bool
}

func QCPlanSHA(p QCPlan) string {
	if p.Scope != "SYNTHETIC_ENGINEERING" || !qcToken(p.Dataset) || !qcToken(p.Version) || !qcToken(p.Unit) || len(p.LevelsPPM) < 2 || len(p.LevelsPPM) > QCMaxLevels || len(p.SampleIDs) < 1 || len(p.SampleIDs) > QCMaxRows {
		return ""
	}
	prev := -1
	for _, q := range p.LevelsPPM {
		if q <= prev || q > 1000000 {
			return ""
		}
		prev = q
	}
	seen := map[string]bool{}
	for _, id := range p.SampleIDs {
		if !qcToken(id) || seen[id] {
			return ""
		}
		seen[id] = true
	}
	b, e := json.Marshal(p)
	if e != nil {
		return ""
	}
	h := sha256.Sum256(append([]byte("QC-plan-v1\x00"), b...))
	return hex.EncodeToString(h[:])
}

// Audit all ordered quantile pairs; equal predictions do not cross. Missing
// values leave pairs UNKNOWN and never imply zero crossings. Exact severity is
// positive low-high in caller units; no predictions are corrected.
func QCAudit(p QCPlan, obs []QCObservation) (QCReport, error) {
	var z QCReport
	bad := func() (QCReport, error) { return z, fmt.Errorf("invalid frozen quantile census") }
	sha := QCPlanSHA(p)
	if sha == "" || len(obs) > QCMaxRows*QCMaxLevels {
		return bad()
	}
	ids := map[string]bool{}
	levels := map[int]bool{}
	for _, id := range p.SampleIDs {
		ids[id] = true
	}
	for _, q := range p.LevelsPPM {
		levels[q] = true
	}
	type key struct {
		ID string
		Q  int
	}
	by := map[key]QCObservation{}
	for _, x := range obs {
		if !qcToken(x.SampleID) || !ids[x.SampleID] || !levels[x.LevelPPM] || x.PlanSHA != sha || !qcFinite(x.Value) || !x.Known && x.Value != 0 {
			return bad()
		}
		k := key{x.SampleID, x.LevelPPM}
		if _, ok := by[k]; ok {
			return bad()
		}
		by[k] = x
	}
	n := len(p.LevelsPPM)
	r := QCReport{PlanSHA: sha, Unit: p.Unit, Status: "PARTIAL_OR_UNKNOWN_SYNTHETIC_DIAGNOSIS", ExpectedRows: len(p.SampleIDs)}
	sum, max := new(big.Rat), new(big.Rat)
	for i, id := range p.SampleIDs {
		row := QCRow{SampleID: id, Status: "PARTIAL_OR_UNKNOWN", Expected: n, ExpectedPairs: n * (n - 1) / 2}
		for a, l := range p.LevelsPPM {
			x := by[key{id, l}]
			if x.Known {
				row.Known++
			} else {
				row.Missing++
			}
			for _, h := range p.LevelsPPM[a+1:] {
				y := by[key{id, h}]
				if !x.Known || !y.Known {
					row.MissingPairs++
					continue
				}
				row.KnownPairs++
				if x.Value > y.Value {
					row.Crossings++
					d := new(big.Rat).Sub(new(big.Rat).SetFloat64(x.Value), new(big.Rat).SetFloat64(y.Value))
					sum.Add(sum, d)
					if d.Cmp(max) > 0 {
						max.Set(d)
					}
					r.Crossings = append(r.Crossings, QCCrossing{id, i, l, h, x.Value, y.Value, d.RatString()})
				}
			}
		}
		if row.Missing == 0 {
			row.Status = "COMPLETE"
			r.CompleteRows++
		}
		r.ExpectedValues += row.Expected
		r.KnownValues += row.Known
		r.MissingValues += row.Missing
		r.ExpectedPairs += row.ExpectedPairs
		r.KnownPairs += row.KnownPairs
		r.MissingPairs += row.MissingPairs
		r.CrossingPairs += row.Crossings
		r.Rows = append(r.Rows, row)
	}
	if r.KnownPairs > 0 {
		r.ObservedCrossingRate = big.NewRat(int64(r.CrossingPairs), int64(r.KnownPairs)).RatString()
		r.ObservedMaxSeverity = max.RatString()
	}
	if r.CrossingPairs > 0 {
		r.ObservedMeanSeverity = sum.Quo(sum, big.NewRat(int64(r.CrossingPairs), 1)).RatString()
	}
	if r.CompleteRows == r.ExpectedRows {
		r.Status = "COMPLETE_SYNTHETIC_DIAGNOSIS"
	}
	return r, nil
}
