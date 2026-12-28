package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"sort"
)

const KILQB06MaxRows = 4096
const KILQB06MaxReward = 1e300

type KILQB06Plan struct {
	Scope, Snapshot, RewardUnit                string
	ExpectedIDs                                []string
	FrozenAt, Cutoff                           int64
	BetaPPM, K, Trim, QuantileNum, QuantileDen int
	Offset                                     float64
}
type KILQB06Reward struct {
	ID, PlanSHA, Status  string
	EventAt, AvailableAt int64
	Value                float64
}
type KILQB06MT07 struct {
	PlanSHA, SequenceSHA string
	Eligible, K, BetaPPM int
	Known                bool
	Q                    float64
}
type KILQB06Value struct {
	Known   bool
	Value   float64
	Exact   string // exact rational pre-rounding, even when nonzero underflows to display zero
	Rounded bool
}
type KILQB06Report struct {
	Scope, Status, PlanSHA, SequenceSHA                                                                         string
	Expected, Received, Eligible, Failed, ExplicitUnknown, Missing                                              int
	Trim, LowerRank                                                                                             int
	Mean, Median, Trimmed, LowerQuantile, MeanQ, MedianQ, TrimmedQ, LowerQuantileQ, CallerMT07Q, ReferenceMT07Q KILQB06Value
	ActualVerified                                                                                              bool
}

func KILQB06DigestOK(s string) bool {
	if len(s) != 64 {
		return false
	}
	b, e := hex.DecodeString(s)
	return e == nil && hex.EncodeToString(b) == s && s != "0000000000000000000000000000000000000000000000000000000000000000"
}
func KILQB06Token(s string) bool {
	if len(s) == 0 || len(s) > 64 {
		return false
	}
	for _, c := range s {
		if !(c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_') {
			return false
		}
	}
	return true
}
func KILQB06Finite(x float64) bool {
	return !math.IsNaN(x) && !math.IsInf(x, 0) && math.Abs(x) <= KILQB06MaxReward
}
func KILQB06PlanSHA(p KILQB06Plan) string {
	if p.Scope != "SYNTHETIC_DEVELOPMENT" || !KILQB06DigestOK(p.Snapshot) || !KILQB06Token(p.RewardUnit) || p.FrozenAt <= 0 || p.Cutoff < p.FrozenAt || len(p.ExpectedIDs) == 0 || len(p.ExpectedIDs) > KILQB06MaxRows || p.BetaPPM < 0 || p.BetaPPM > 1000000 || p.K < 1 || p.K > len(p.ExpectedIDs) || p.Trim < 0 || p.Trim > KILQB06MaxRows || p.QuantileNum < 1 || p.QuantileNum > p.QuantileDen || p.QuantileDen > 10000 || !KILQB06Finite(p.Offset) {
		return ""
	}
	seen := map[string]bool{}
	for _, id := range p.ExpectedIDs {
		if !KILQB06DigestOK(id) || seen[id] {
			return ""
		}
		seen[id] = true
	}
	b, _ := json.Marshal(p)
	h := sha256.Sum256(append([]byte("KILQB06/plan/v1\x00"), b...))
	return hex.EncodeToString(h[:])
}
func kilQB06ExactMean(v []float64) *big.Rat {
	if len(v) == 0 {
		return nil
	}
	s := new(big.Rat)
	for _, x := range v {
		s.Add(s, new(big.Rat).SetFloat64(x))
	}
	return s.Quo(s, new(big.Rat).SetInt64(int64(len(v))))
}
func kilQB06Value(r *big.Rat) KILQB06Value {
	if r == nil {
		return KILQB06Value{}
	}
	v, exact := r.Float64()
	return KILQB06Value{Known: v != 0 || r.Sign() == 0, Value: v, Exact: r.RatString(), Rounded: !exact}
}
func kilQB06Pair(r *big.Rat, offset float64) (KILQB06Value, KILQB06Value) {
	if r == nil {
		return KILQB06Value{}, KILQB06Value{}
	}
	return kilQB06Value(r), kilQB06Value(new(big.Rat).Add(r, new(big.Rat).SetFloat64(offset)))
}

// Fixed exact empirical conventions: median averages central pair when even,
// symmetric integer trimming drops exactly Trim observations per side, and
// lower quantile is nearest-rank ceil(n*num/den), one based. Means use exact
// binary64 rational input arithmetic then round once. Every heuristic sees
// the same visible eligible sequence; unknown/failure are never zero-filled.
// Caller MT07 Q is separately supplied and checked against an independent
// sorted exact reference r+beta*mean(top-k)+(1-beta)*max(top-k), where
// beta is exact PPM, and final conversion rounds once. No heap or actual
// financial estimator is implemented. The offset is applied equally to alternate backups.
func KILQB06Compare(p KILQB06Plan, rows []KILQB06Reward, mt *KILQB06MT07) (KILQB06Report, error) {
	fail := func() (KILQB06Report, error) {
		return KILQB06Report{}, fmt.Errorf("INVALID synthetic backup comparison")
	}
	sha := KILQB06PlanSHA(p)
	if sha == "" || len(rows) > KILQB06MaxRows {
		return fail()
	}
	expected := map[string]bool{}
	for _, id := range p.ExpectedIDs {
		expected[id] = true
	}
	by := map[string]KILQB06Reward{}
	for _, x := range rows {
		if x.AvailableAt > p.Cutoff {
			continue
		}
		// An UNKNOWN placeholder without an actual receipt carries no as-of
		// evidence. Treat it as absent; only received explicit UNKNOWN contributes.
		if x.Status == "UNKNOWN" && x.AvailableAt == 0 {
			if x.Value != 0 {
				return fail()
			}
			continue
		}
		if !KILQB06DigestOK(x.ID) || !expected[x.ID] || x.PlanSHA != sha || x.EventAt <= p.FrozenAt || x.EventAt > p.Cutoff {
			return fail()
		}
		if _, ok := by[x.ID]; ok {
			return fail()
		}
		switch x.Status {
		case "KNOWN":
			if x.AvailableAt < x.EventAt || !KILQB06Finite(x.Value) {
				return fail()
			}
		case "FAILED":
			if x.AvailableAt < x.EventAt || x.Value != 0 {
				return fail()
			}
		case "UNKNOWN":
			if x.AvailableAt < x.EventAt || x.Value != 0 {
				return fail()
			}
		default:
			return fail()
		}
		by[x.ID] = x
	}
	r := KILQB06Report{Scope: "SYNTHETIC_SEARCH_HEURISTICS_CONDITIONAL_ON_ELIGIBLE", Status: "UNKNOWN_NO_ELIGIBLE", PlanSHA: sha, Expected: len(p.ExpectedIDs), Received: len(by), Trim: p.Trim}
	var values []float64
	seq := make([]KILQB06Reward, 0, len(p.ExpectedIDs))
	for _, id := range p.ExpectedIDs {
		x, ok := by[id]
		if !ok {
			r.Missing++
			x = KILQB06Reward{ID: id, PlanSHA: sha, Status: "MISSING"}
		}
		seq = append(seq, x)
		switch x.Status {
		case "KNOWN":
			r.Eligible++
			values = append(values, x.Value)
		case "FAILED":
			r.Failed++
		case "UNKNOWN":
			r.ExplicitUnknown++
		}
	}
	b, _ := json.Marshal(seq)
	h := sha256.Sum256(append([]byte("KILQB06/sequence/v1\x00"), b...))
	r.SequenceSHA = hex.EncodeToString(h[:])
	n := len(values)
	sort.Float64s(values)
	if n > 0 {
		r.Status = "ELIGIBLE_SYNTHETIC_COMPARISON"
		r.Mean, r.MeanQ = kilQB06Pair(kilQB06ExactMean(values), p.Offset)
		r.Median, r.MedianQ = kilQB06Pair(kilQB06ExactMean(values[(n-1)/2:n/2+1]), p.Offset)
		if n > 2*p.Trim {
			r.Trimmed, r.TrimmedQ = kilQB06Pair(kilQB06ExactMean(values[p.Trim:n-p.Trim]), p.Offset)
		}
		rank := (n*p.QuantileNum + p.QuantileDen - 1) / p.QuantileDen
		r.LowerRank = rank
		r.LowerQuantile, r.LowerQuantileQ = kilQB06Pair(new(big.Rat).SetFloat64(values[rank-1]), p.Offset)
	}
	if n >= p.K {
		mean := kilQB06ExactMean(values[n-p.K:])
		max := new(big.Rat).SetFloat64(values[n-1])
		beta := new(big.Rat).SetFrac64(int64(p.BetaPPM), 1000000)
		other := new(big.Rat).Sub(big.NewRat(1, 1), beta)
		q := new(big.Rat).Add(new(big.Rat).Mul(beta, mean), new(big.Rat).Mul(other, max))
		q.Add(q, new(big.Rat).SetFloat64(p.Offset))
		r.ReferenceMT07Q = kilQB06Value(q)
	}
	if mt != nil {
		if mt.PlanSHA != sha || mt.SequenceSHA != r.SequenceSHA || mt.Eligible != n || mt.K != p.K || mt.BetaPPM != p.BetaPPM {
			return fail()
		}
		if mt.Known {
			if n < p.K || math.IsNaN(mt.Q) || math.IsInf(mt.Q, 0) || math.Abs(mt.Q) > 2*KILQB06MaxReward {
				return fail()
			}
			if !r.ReferenceMT07Q.Known || mt.Q != r.ReferenceMT07Q.Value {
				return fail()
			}
			r.CallerMT07Q = r.ReferenceMT07Q
		} else if mt.Q != 0 {
			return fail()
		}
	}
	return r, nil
}
