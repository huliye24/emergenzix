package strategy

import (
	"fmt"
	"math"
	"math/big"
	"strings"
)

// KILDIV04 audits a supplied, frozen training-only linear witness. It does
// not fit weights, estimate correlations, select factors, or infer usefulness.
// Exact rank is a small bounded diagnostic, not an optimizer.
const KILDIV04MaxFactors = 16
const KILDIV04MaxRows = 512
const KILDIV04MaxValue = 1000000

type KILDIV04Identity struct {
	Scope, Dataset, Version, Source, Unit, Candidate string
	Horizon                                          int64
}
type KILDIV04RowKey struct {
	ID string
	At int64
}
type KILDIV04Plan struct {
	Identity                                               KILDIV04Identity
	Pool                                                   []string
	TrainManifest, DevManifest, CoefficientReceipt         string
	Train, Development                                     []KILDIV04RowKey
	FrozenAt, Cutoff                                       int64
	ResidualBound, MinCandidateNorm, HighPairwiseThreshold float64
}
type KILDIV04Coefficients struct {
	Identity               KILDIV04Identity
	Pool                   []string
	TrainManifest, Receipt string
	AvailableAt            int64
	Weights                []float64
}
type KILDIV04PairEvidence struct {
	Identity              KILDIV04Identity
	Factor, TrainManifest string
	AvailableAt           int64
	Known                 bool
	SignedCorrelation     float64
}
type KILDIV04Row struct {
	Identity       KILDIV04Identity
	Pool           []string
	Manifest       string
	Key            KILDIV04RowKey
	Known          bool
	AvailableAt    int64
	LegAvailableAt []int64 // candidate, then pool; max is AvailableAt
	Candidate      float64
	PoolValues     []float64
}
type KILDIV04SplitResult struct {
	Expected, Observed, Unknown, Rank    int
	RankKnown, WitnessKnown, WithinBound bool
	CandidateNorm, ResidualNorm          float64
	Status                               string
}
type KILDIV04Report struct {
	Identity                                               KILDIV04Identity
	Pool                                                   []string
	TrainManifest, DevManifest, CoefficientReceipt         string
	FrozenAt, Cutoff                                       int64
	ResidualBound, MinCandidateNorm, HighPairwiseThreshold float64
	Train, Development                                     KILDIV04SplitResult
	CoefficientBound, PairwiseScreenKnown, NoHighPairwise  bool
	MaxAbsPairwise                                         float64
	PairwiseExpected, PairwiseObserved                     int
	MeritStatus, OverallStatus                             string
}

func KILDIV04Token(v string) bool { return len(v) > 0 && len(v) <= 128 && strings.TrimSpace(v) == v }
func KILDIV04Bound(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0) && math.Abs(v) <= KILDIV04MaxValue
}
func KILDIV04SHA(v string) bool {
	if len(v) != 64 {
		return false
	}
	nonzero := false
	for _, c := range v {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
		nonzero = nonzero || c != '0'
	}
	return nonzero
}
func KILDIV04Same(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i, v := range a {
		if v != b[i] {
			return false
		}
	}
	return true
}
func kildIV04R(v float64) *big.Rat { return new(big.Rat).SetFloat64(v) }
func kildIV04Sqrt(x *big.Rat) (float64, bool) {
	f := new(big.Float).SetPrec(256).SetRat(x)
	f.Sqrt(f)
	v, _ := f.Float64()
	return v, !math.IsNaN(v) && !math.IsInf(v, 0) && (v != 0 || x.Sign() == 0)
}

// Compute exact rank of supplied column vectors with bounded matrix size.
// No solving for coefficients or fitting any predictive model.
func kildIV04Rank(rows []KILDIV04Row, n int) int {
	m := make([][]*big.Rat, len(rows))
	for i, r := range rows {
		m[i] = make([]*big.Rat, n)
		for j, v := range r.PoolValues {
			m[i][j] = kildIV04R(v)
		}
	}
	rank := 0
	for j := 0; j < n && rank < len(m); j++ {
		k := rank
		for k < len(m) && m[k][j].Sign() == 0 {
			k++
		}
		if k == len(m) {
			continue
		}
		m[rank], m[k] = m[k], m[rank]
		pivot := new(big.Rat).Set(m[rank][j])
		for k = rank + 1; k < len(m); k++ {
			if m[k][j].Sign() == 0 {
				continue
			}
			factor := new(big.Rat).Quo(m[k][j], pivot)
			for l := j; l < n; l++ {
				m[k][l].Sub(m[k][l], new(big.Rat).Mul(factor, m[rank][l]))
			}
		}
		rank++
	}
	return rank
}
func KILDIV04Audit(p KILDIV04Plan, c KILDIV04Coefficients, pairs []KILDIV04PairEvidence, train, dev []KILDIV04Row) (KILDIV04Report, error) {
	var z KILDIV04Report
	id := p.Identity
	n := len(p.Pool)
	if (id.Scope != "SYNTHETIC" && id.Scope != "OFFLINE_DEVELOPMENT") || !KILDIV04Token(id.Dataset) || !KILDIV04Token(id.Version) || !KILDIV04Token(id.Source) || !KILDIV04Token(id.Unit) || !KILDIV04Token(id.Candidate) || id.Horizon <= 0 || n <= 0 || n > KILDIV04MaxFactors || !KILDIV04SHA(p.TrainManifest) || !KILDIV04SHA(p.DevManifest) || p.TrainManifest == p.DevManifest || !KILDIV04SHA(p.CoefficientReceipt) || p.FrozenAt <= 0 || p.Cutoff <= p.FrozenAt || len(p.Train) < 3 || len(p.Train) > KILDIV04MaxRows || len(p.Development) < 2 || len(p.Development) > KILDIV04MaxRows || len(pairs) > n || !KILDIV04Bound(p.ResidualBound) || p.ResidualBound < 0 || !KILDIV04Bound(p.MinCandidateNorm) || p.MinCandidateNorm <= 0 || !KILDIV04Bound(p.HighPairwiseThreshold) || p.HighPairwiseThreshold <= 0 || p.HighPairwiseThreshold > 1 {
		return z, fmt.Errorf("invalid frozen DIV04 plan")
	}
	pool := map[string]bool{}
	for _, s := range p.Pool {
		if !KILDIV04Token(s) || s == id.Candidate || pool[s] {
			return z, fmt.Errorf("invalid ordered pool")
		}
		pool[s] = true
	}
	ids := map[string]bool{}
	lastTrain := int64(0)
	checkPlan := func(keys []KILDIV04RowKey, training bool) bool {
		last := int64(0)
		for _, k := range keys {
			if !KILDIV04Token(k.ID) || ids[k.ID] || k.At <= last || k.At <= 0 {
				return false
			}
			ids[k.ID] = true
			last = k.At
			if training {
				if k.At > p.FrozenAt || id.Horizon > p.FrozenAt-k.At {
					return false
				}
				lastTrain = k.At + id.Horizon
			} else {
				if k.At <= p.FrozenAt || k.At > p.Cutoff || id.Horizon > p.Cutoff-k.At {
					return false
				}
			}
		}
		return true
	}
	if !checkPlan(p.Train, true) || !checkPlan(p.Development, false) {
		return z, fmt.Errorf("invalid/disjoint split manifest")
	}
	if c.Identity != id || !KILDIV04Same(c.Pool, p.Pool) || c.TrainManifest != p.TrainManifest || c.Receipt != p.CoefficientReceipt || c.AvailableAt < lastTrain || c.AvailableAt > p.FrozenAt || len(c.Weights) != n {
		return z, fmt.Errorf("coefficient receipt not bound to training")
	}
	w := make([]*big.Rat, n)
	for i, v := range c.Weights {
		if !KILDIV04Bound(v) {
			return z, fmt.Errorf("invalid coefficient")
		}
		w[i] = kildIV04R(v)
	}
	r := KILDIV04Report{Identity: id, Pool: append([]string(nil), p.Pool...), TrainManifest: p.TrainManifest, DevManifest: p.DevManifest, CoefficientReceipt: p.CoefficientReceipt, FrozenAt: p.FrozenAt, Cutoff: p.Cutoff, ResidualBound: p.ResidualBound, MinCandidateNorm: p.MinCandidateNorm, HighPairwiseThreshold: p.HighPairwiseThreshold, CoefficientBound: true, PairwiseExpected: n, MeritStatus: "NOT_EVALUATED_NO_TARGET_OUTCOMES", OverallStatus: "UNKNOWN"}
	pairSeen := map[string]bool{}
	pairAvailable := map[string]KILDIV04PairEvidence{}
	for _, v := range pairs {
		if v.Identity != id || !pool[v.Factor] || pairSeen[v.Factor] || v.TrainManifest != p.TrainManifest || v.AvailableAt < lastTrain {
			return z, fmt.Errorf("invalid pairwise receipt")
		}
		pairSeen[v.Factor] = true
		if v.AvailableAt > p.FrozenAt {
			continue
		}
		if !KILDIV04Bound(v.SignedCorrelation) || math.Abs(v.SignedCorrelation) > 1 || (!v.Known && v.SignedCorrelation != 0) {
			return z, fmt.Errorf("invalid signed correlation")
		}
		if v.Known {
			pairAvailable[v.Factor] = v
		}
	}
	split := func(rows []KILDIV04Row, keys []KILDIV04RowKey, manifest string, cutoff int64, training bool) (KILDIV04SplitResult, bool) {
		out := KILDIV04SplitResult{Expected: len(keys), Status: "UNKNOWN_INCOMPLETE_ROWS"}
		if len(rows) > len(keys) {
			return out, false
		}
		by := map[KILDIV04RowKey]bool{}
		for _, k := range keys {
			by[k] = true
		}
		seen := map[KILDIV04RowKey]bool{}
		observed := []KILDIV04Row{}
		for _, v := range rows {
			if v.Identity != id || !KILDIV04Same(v.Pool, p.Pool) || v.Manifest != manifest || !by[v.Key] || seen[v.Key] {
				return out, false
			}
			seen[v.Key] = true
			if !v.Known {
				if v.AvailableAt != 0 || v.Candidate != 0 || len(v.PoolValues) != 0 || len(v.LegAvailableAt) != 0 {
					return out, false
				}
				continue
			}
			if len(v.LegAvailableAt) != n+1 {
				return out, false
			}
			maxAt := int64(0)
			for _, a := range v.LegAvailableAt {
				if a < v.Key.At+id.Horizon {
					return out, false
				}
				if a > maxAt {
					maxAt = a
				}
			}
			if maxAt != v.AvailableAt {
				return out, false
			}
			if v.AvailableAt > cutoff {
				continue
			}
			if training && v.AvailableAt > c.AvailableAt {
				return out, false
			} // coefficients cannot predate complete training evidence
			if !KILDIV04Bound(v.Candidate) || len(v.PoolValues) != n {
				return out, false
			}
			for _, x := range v.PoolValues {
				if !KILDIV04Bound(x) {
					return out, false
				}
			}
			observed = append(observed, v)
		}
		out.Observed = len(observed)
		out.Unknown = out.Expected - out.Observed
		if out.Unknown > 0 {
			return out, true
		}
		out.Rank = kildIV04Rank(observed, n)
		out.RankKnown = true
		candSq, resSq := new(big.Rat), new(big.Rat)
		for _, v := range observed {
			a := kildIV04R(v.Candidate)
			candSq.Add(candSq, new(big.Rat).Mul(a, a))
			res := new(big.Rat).Set(a)
			for j, x := range v.PoolValues {
				res.Sub(res, new(big.Rat).Mul(w[j], kildIV04R(x)))
			}
			resSq.Add(resSq, new(big.Rat).Mul(res, res))
		}
		min := kildIV04R(p.MinCandidateNorm)
		if candSq.Cmp(new(big.Rat).Mul(min, min)) < 0 {
			out.Status = "UNKNOWN_NEAR_ZERO_CANDIDATE"
			return out, true
		}
		var ok bool
		out.CandidateNorm, ok = kildIV04Sqrt(candSq)
		if !ok {
			return out, false
		}
		out.ResidualNorm, ok = kildIV04Sqrt(resSq)
		if !ok {
			return out, false
		}
		lim := kildIV04R(p.ResidualBound)
		out.WithinBound = resSq.Cmp(new(big.Rat).Mul(lim, lim)) <= 0
		out.WitnessKnown = true
		out.Status = "WITNESS_OUTSIDE_BOUND"
		if out.WithinBound {
			out.Status = "SUPPLIED_WITNESS_WITHIN_BOUND"
		}
		return out, true
	}
	a, ok := split(train, p.Train, p.TrainManifest, p.FrozenAt, true)
	if !ok {
		return z, fmt.Errorf("invalid training rows")
	}
	b, ok := split(dev, p.Development, p.DevManifest, p.Cutoff, false)
	if !ok {
		return z, fmt.Errorf("invalid development rows")
	}
	r.Train = a
	r.Development = b
	// Complete matched training rows are required for any supplied pairwise
	// coefficient to be interpretable. A finite vector has positive centered
	// variance exactly iff it contains distinct values; no estimator needed.
	if a.Unknown == 0 && a.Observed >= 3 {
		maxAt := int64(0)
		candidateVaries := false
		poolVaries := make([]bool, n)
		for _, v := range train {
			if v.AvailableAt > maxAt {
				maxAt = v.AvailableAt
			}
			if v.Candidate != train[0].Candidate {
				candidateVaries = true
			}
			for j, x := range v.PoolValues {
				if x != train[0].PoolValues[j] {
					poolVaries[j] = true
				}
			}
		}
		for j, factor := range p.Pool {
			if v, exists := pairAvailable[factor]; exists {
				if v.AvailableAt < maxAt {
					return z, fmt.Errorf("pairwise receipt predates actual training support")
				}
				if candidateVaries && poolVaries[j] {
					r.PairwiseObserved++
					if abs := math.Abs(v.SignedCorrelation); abs > r.MaxAbsPairwise {
						r.MaxAbsPairwise = abs
					}
				}
			}
		}
	}
	r.PairwiseScreenKnown = r.PairwiseObserved == n
	r.NoHighPairwise = r.PairwiseScreenKnown && r.MaxAbsPairwise < p.HighPairwiseThreshold
	if !a.WitnessKnown {
		r.OverallStatus = "UNKNOWN_TRAIN_WITNESS"
	} else if !a.WithinBound {
		r.OverallStatus = "TRAIN_WITNESS_OUTSIDE_BOUND"
	} else if !b.WitnessKnown {
		r.OverallStatus = "UNKNOWN_DEVELOPMENT_WITNESS"
	} else if !b.WithinBound {
		r.OverallStatus = "FROZEN_WITNESS_DEVELOPMENT_DRIFT"
	} else {
		r.OverallStatus = "FROZEN_WITNESS_SUPPORTED"
	}
	return r, nil
}
