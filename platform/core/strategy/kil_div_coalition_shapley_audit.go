package strategy

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"math"
	"math/big"
	"math/bits"
	"strings"
)

const (
	KILDIV05MaxFactors     = 12
	KILDIV05MaxCoalitions  = 1 << KILDIV05MaxFactors
	KILDIV05MaxTerms       = KILDIV05MaxFactors * (1 << (KILDIV05MaxFactors - 1))
	KILDIV05SyntheticScope = "SYNTHETIC_DEVELOPMENT"
	KILDIV05StatusComplete = "OFFLINE_ATTRIBUTION"
	KILDIV05StatusUnknown  = "UNKNOWN"
	KILDIV05StatusInvalid  = "INVALID"
)

// KILDIV05Protocol freezes the common synthetic refit and evaluation settings.
// These identities are caller-supplied metadata; the primitive does not
// authenticate source rights, actual cohort disjointness or model fit receipts.
type KILDIV05Protocol struct {
	Scope, SnapshotID, DataRevision, TrainCohort, DevelopmentCohort                 string
	TrainFitProtocol, RefitProtocol, EvalProtocol, CostProtocol, MetricID, BudgetID string
	FactorFamilySHA256                                                              string // canonical ordered identities defining mask bit positions
	Cutoff                                                                          int64
}

// KILDIV05Coalition uses the bit mask of frozen Factors order. Known=false
// distinguishes missing score from an observed zero. Score payload of an
// unavailable row is never treated as evidence. Refit/score receipts are
// subset-specific immutable identifiers; all protocol fields must match.
type KILDIV05Coalition struct {
	Mask                      uint64
	Protocol                  KILDIV05Protocol
	ReceiptID, RefitReceiptID string
	AvailableAt               int64
	Known                     bool
	Score                     float64
}
type KILDIV05Input struct {
	Protocol   KILDIV05Protocol
	Factors    []string
	Coalitions []KILDIV05Coalition
}
type KILDIV05Contribution struct {
	FactorID string
	Phi      float64
}
type KILDIV05Report struct {
	Status, Reason                             string
	Protocol                                   KILDIV05Protocol
	Expected, Supported, Terms                 int
	Contributions                              []KILDIV05Contribution
	FullMinusEmpty, Total, Residual, Tolerance float64
}

func kildiv05ID(s string) bool      { return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s }
func kildiv05Finite(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }

// KILDIV05FactorFamilyHash binds the ordered factor IDs to exact mask bit
// positions, using a domain-separated length-framed encoding of raw string
// bytes. This is structural binding, not authentication of external receipts.
func KILDIV05FactorFamilyHash(factors []string) (string, error) {
	if len(factors) < 1 || len(factors) > KILDIV05MaxFactors {
		return "", errors.New("invalid factor family")
	}
	seen := make(map[string]bool, len(factors))
	h := sha256.New()
	h.Write([]byte("KILDIV05/ordered-factor-family/v1\x00"))
	h.Write([]byte{byte(len(factors))})
	var size [2]byte
	for _, id := range factors {
		if !kildiv05ID(id) || seen[id] {
			return "", errors.New("invalid or duplicate factor identity")
		}
		seen[id] = true
		binary.BigEndian.PutUint16(size[:], uint16(len(id)))
		h.Write(size[:])
		h.Write([]byte(id))
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
func kildiv05ValidProtocol(p KILDIV05Protocol) bool {
	if p.Scope != KILDIV05SyntheticScope || p.Cutoff <= 0 || p.TrainCohort == p.DevelopmentCohort {
		return false
	}
	for _, s := range []string{p.SnapshotID, p.DataRevision, p.TrainCohort, p.DevelopmentCohort, p.TrainFitProtocol, p.RefitProtocol, p.EvalProtocol, p.CostProtocol, p.MetricID, p.BudgetID} {
		if !kildiv05ID(s) {
			return false
		}
	}
	return true
}
func kildiv05Invalid(reason string) (KILDIV05Report, error) {
	return KILDIV05Report{Status: KILDIV05StatusInvalid, Reason: reason}, errors.New(reason)
}
func kildiv05Rounded(r *big.Rat) (float64, bool) {
	v, _ := r.Float64()
	// A nonzero exact result rounded to signed zero is unrepresentable, not
	// a zero contribution. Fail closed before reconciliation tolerance.
	return v, kildiv05Finite(v) && !(v == 0 && r.Sign() != 0)
}

// KILDIV05ComputeExactShapley uses exact rational arithmetic for supplied
// finite binary64 scores and integer factorial/binomial weights. N<=12
// bounds every shift, allocation, term count and rational bit size. Output
// conversion rounds once per contribution; unrepresentable results fail closed.
// Efficiency is checked exactly before conversion, then on the exact sum of
// returned binary64 contributions using tolerance 1e-12*max(1, |full-empty|,
// sum |phi_i|). No missing subset is imputed, and no causal/empirical return,
// portfolio selection, order, or actual training authority is inferred.
func KILDIV05ComputeExactShapley(in KILDIV05Input) (KILDIV05Report, error) {
	n := len(in.Factors)
	if n < 1 || n > KILDIV05MaxFactors || !kildiv05ValidProtocol(in.Protocol) {
		return kildiv05Invalid("invalid factor family or protocol")
	}
	expected := 1 << n
	terms := n * (expected / 2)
	if expected > KILDIV05MaxCoalitions || terms > KILDIV05MaxTerms || len(in.Coalitions) > expected {
		return kildiv05Invalid("coalition or work bound exceeded")
	}
	familyHash, err := KILDIV05FactorFamilyHash(in.Factors)
	if err != nil || in.Protocol.FactorFamilySHA256 != familyHash {
		return kildiv05Invalid("ordered factor family identity mismatch")
	}
	seen := make([]bool, expected)
	values := make([]*big.Rat, expected)
	receipts := make(map[string]bool, len(in.Coalitions))
	refits := make(map[string]bool, len(in.Coalitions))
	supported := 0
	for _, c := range in.Coalitions {
		if c.Mask >= uint64(expected) || seen[c.Mask] {
			return kildiv05Invalid("invalid or duplicate coalition mask")
		}
		seen[c.Mask] = true
		if c.Protocol != in.Protocol {
			return kildiv05Invalid("mismatched fit/eval protocol or cohort")
		}
		if !c.Known || c.AvailableAt == 0 || c.AvailableAt > in.Protocol.Cutoff {
			continue
		}
		if c.AvailableAt < 0 || !kildiv05ID(c.ReceiptID) || !kildiv05ID(c.RefitReceiptID) || receipts[c.ReceiptID] || refits[c.RefitReceiptID] || !kildiv05Finite(c.Score) {
			return kildiv05Invalid("invalid, duplicate or nonfinite coalition evidence")
		}
		receipts[c.ReceiptID], refits[c.RefitReceiptID] = true, true
		values[c.Mask] = new(big.Rat).SetFloat64(c.Score)
		supported++
	}
	if supported != expected {
		return KILDIV05Report{Status: KILDIV05StatusUnknown, Reason: "INCOMPLETE_OR_UNAVAILABLE_COALITION_EVIDENCE", Protocol: in.Protocol, Expected: expected, Supported: supported}, nil
	}
	// N<=12 ensures these factorials fit int64. Precompute exact rational
	// weights once per subset size.
	fact := make([]int64, n+1)
	fact[0] = 1
	for i := 1; i <= n; i++ {
		fact[i] = fact[i-1] * int64(i)
	}
	weight := make([]*big.Rat, n)
	for s := 0; s < n; s++ {
		weight[s] = big.NewRat(fact[s]*fact[n-s-1], fact[n])
	}
	exactTotal := new(big.Rat)
	roundedTotal := new(big.Rat)
	sumAbs := new(big.Rat)
	out := make([]KILDIV05Contribution, n)
	for i, id := range in.Factors {
		total := new(big.Rat)
		for mask := 0; mask < expected; mask++ {
			if mask&(1<<i) != 0 {
				continue
			}
			diff := new(big.Rat).Sub(values[mask|(1<<i)], values[mask])
			diff.Mul(diff, weight[bits.OnesCount(uint(mask))])
			total.Add(total, diff)
		}
		exactTotal.Add(exactTotal, total)
		v, ok := kildiv05Rounded(total)
		if !ok {
			return kildiv05Invalid("contribution outside finite float64 range")
		}
		out[i] = KILDIV05Contribution{id, v}
		rounded := new(big.Rat).SetFloat64(v)
		roundedTotal.Add(roundedTotal, rounded)
		sumAbs.Add(sumAbs, new(big.Rat).Abs(rounded))
	}
	delta := new(big.Rat).Sub(values[expected-1], values[0])
	if exactTotal.Cmp(delta) != 0 {
		return kildiv05Invalid("exact efficiency reconciliation failed")
	}
	residual := new(big.Rat).Sub(roundedTotal, delta)
	scale := big.NewRat(1, 1)
	absDelta := new(big.Rat).Abs(delta)
	if absDelta.Cmp(scale) > 0 {
		scale = absDelta
	}
	if sumAbs.Cmp(scale) > 0 {
		scale = sumAbs
	}
	tol := new(big.Rat).Quo(scale, big.NewRat(1000000000000, 1))
	if new(big.Rat).Abs(residual).Cmp(tol) > 0 {
		return kildiv05Invalid("rounded efficiency outside tolerance")
	}
	d, okD := kildiv05Rounded(delta)
	t, okT := kildiv05Rounded(roundedTotal)
	res, okR := kildiv05Rounded(residual)
	epsilon, okE := kildiv05Rounded(tol)
	if !okD || !okT || !okR || !okE {
		return kildiv05Invalid("reconciliation outside finite float64 range")
	}
	return KILDIV05Report{Status: KILDIV05StatusComplete, Reason: "COMPLETE_FROZEN_COALITIONS", Protocol: in.Protocol, Expected: expected, Supported: supported, Terms: terms, Contributions: out, FullMinusEmpty: d, Total: t, Residual: res, Tolerance: epsilon}, nil
}
