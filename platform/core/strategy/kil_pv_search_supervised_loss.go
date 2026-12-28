package strategy

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"math"
	"math/big"
	"strings"
)

const KILPV04MaxActions = 4096
const KILPV04MaxVisits uint64 = 1000000000000

type KILPV04Identity struct{ Scope, DatasetSHA, StateSHA, VisitPolicySHA, RewardContractSHA, ActionSchemaSHA string }
type KILPV04Plan struct {
	Identity                         KILPV04Identity
	FrozenAt, Cutoff                 int64
	Actions                          []string
	Legal                            []bool
	PolicyMode, ValueLoss, Reduction string
	ValueCoefficient, HuberDelta     float64
}
type KILPV04Target struct {
	Identity                                                               KILPV04Identity
	PlanSHA, StateReceiptSHA, VisitReceiptSHA, RewardReceiptSHA, TargetSHA string
	StateAvailableAt, VisitAvailableAt, RewardAvailableAt                  int64
	VisitKnown, RewardKnown                                                bool
	Visits                                                                 []uint64
	Pi                                                                     []float64
	Z                                                                      float64
}
type KILPV04Prediction struct {
	Identity    KILPV04Identity
	PlanSHA     string
	ActionOrder []string
	Logits      []float64
	Value       float64
}
type KILPV04LossResult struct {
	Status, Reduction, PolicyMode, ValueLossKind              string
	RawValueDisplayUnderflow                                  bool
	PolicyKnown, ValueKnown, ActualVerified                   bool
	PolicyLoss, RawValueLoss, ValueLoss, TotalLoss, GradValue float64
	GradLogits                                                []float64
	LegalActions                                              int
	VisitCount                                                uint64
}

func kILPV04sha(s string) bool {
	if len(s) != 64 || s != strings.ToLower(s) || s == strings.Repeat("0", 64) {
		return false
	}
	_, e := hex.DecodeString(s)
	return e == nil
}
func kILPV04id(s string) bool {
	return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s && !strings.ContainsAny(s, "\x00\n\r\t")
}
func kILPV04finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
func kILPV04hash(domain string, stringsIn []string, nums []uint64) string {
	h := sha256.New()
	num := func(v uint64) { var b [8]byte; binary.BigEndian.PutUint64(b[:], v); h.Write(b[:]) }
	str := func(s string) { num(uint64(len(s))); h.Write([]byte(s)) }
	str(domain)
	num(uint64(len(stringsIn)))
	for _, s := range stringsIn {
		str(s)
	}
	num(uint64(len(nums)))
	for _, v := range nums {
		num(v)
	}
	return hex.EncodeToString(h.Sum(nil))
}
func KILPV04ActionSchemaDigest(actions []string) string {
	if len(actions) < 1 || len(actions) > KILPV04MaxActions {
		return ""
	}
	seen := map[string]bool{}
	for _, s := range actions {
		if !kILPV04id(s) || seen[s] {
			return ""
		}
		seen[s] = true
	}
	return kILPV04hash("KILPV04-actions-v1", actions, nil)
}
func KILPV04PlanDigest(p KILPV04Plan) string {
	id := p.Identity
	for _, s := range []string{id.DatasetSHA, id.StateSHA, id.VisitPolicySHA, id.RewardContractSHA, id.ActionSchemaSHA} {
		if !kILPV04sha(s) {
			return ""
		}
	}
	if id.Scope != "SYNTHETIC_TRAIN_ONLY" || p.FrozenAt <= 0 || p.Cutoff < p.FrozenAt || KILPV04ActionSchemaDigest(p.Actions) != id.ActionSchemaSHA || len(p.Legal) != len(p.Actions) || p.Reduction != "PER_EXAMPLE_SUM" || !kILPV04finite(p.ValueCoefficient) || p.ValueCoefficient < 0 || p.ValueCoefficient > 1e6 || !kILPV04finite(p.HuberDelta) {
		return ""
	}
	legal := 0
	nums := []uint64{uint64(p.FrozenAt), uint64(p.Cutoff), math.Float64bits(p.ValueCoefficient), math.Float64bits(p.HuberDelta)}
	for _, b := range p.Legal {
		if b {
			legal++
			nums = append(nums, 1)
		} else {
			nums = append(nums, 0)
		}
	}
	if !(p.PolicyMode == "VISIT_POLICY" && legal > 0 || p.PolicyMode == "TERMINAL_VALUE_ONLY" && legal == 0) || !(p.ValueLoss == "MSE" && p.HuberDelta == 0 || p.ValueLoss == "HUBER" && p.HuberDelta > 0 && p.HuberDelta <= 2) {
		return ""
	}
	return kILPV04hash("KILPV04-plan-v1", []string{id.Scope, id.DatasetSHA, id.StateSHA, id.VisitPolicySHA, id.RewardContractSHA, id.ActionSchemaSHA, p.PolicyMode, p.ValueLoss, p.Reduction}, nums)
}

// Canonical caller-declared content identity binds the frozen target bytes
// and receipt/time metadata; it is not authentication of an external reward.
func KILPV04TargetDigest(t KILPV04Target) string {
	id := t.Identity
	for _, s := range []string{id.DatasetSHA, id.StateSHA, id.VisitPolicySHA, id.RewardContractSHA, id.ActionSchemaSHA, t.PlanSHA, t.StateReceiptSHA} {
		if !kILPV04sha(s) {
			return ""
		}
	}
	if id.Scope != "SYNTHETIC_TRAIN_ONLY" || len(t.Visits) > KILPV04MaxActions || len(t.Pi) != len(t.Visits) || !kILPV04finite(t.Z) || t.StateAvailableAt <= 0 {
		return ""
	}
	if t.VisitKnown && !kILPV04sha(t.VisitReceiptSHA) || !t.VisitKnown && (t.VisitReceiptSHA != "" || len(t.Visits) != 0 || t.VisitAvailableAt != 0) || t.RewardKnown && !kILPV04sha(t.RewardReceiptSHA) || !t.RewardKnown && (t.RewardReceiptSHA != "" || t.Z != 0 || t.RewardAvailableAt != 0) {
		return ""
	}
	nums := []uint64{uint64(t.StateAvailableAt), uint64(t.VisitAvailableAt), uint64(t.RewardAvailableAt), math.Float64bits(t.Z)}
	if t.VisitKnown {
		nums = append(nums, 1)
	} else {
		nums = append(nums, 0)
	}
	if t.RewardKnown {
		nums = append(nums, 1)
	} else {
		nums = append(nums, 0)
	}
	for j, v := range t.Visits {
		if v > KILPV04MaxVisits || !kILPV04finite(t.Pi[j]) {
			return ""
		}
		nums = append(nums, v, math.Float64bits(t.Pi[j]))
	}
	return kILPV04hash("KILPV04-target-v1", []string{id.Scope, id.DatasetSHA, id.StateSHA, id.VisitPolicySHA, id.RewardContractSHA, id.ActionSchemaSHA, t.PlanSHA, t.StateReceiptSHA, t.VisitReceiptSHA, t.RewardReceiptSHA}, nums)
}

// One synthetic supervised MCTS visit example, not PPO and not a model update.
// Visit probabilities must equal correctly rounded integer visit fractions;
// this fixes normalization exactly, without silently renormalizing targets.
// Softmax denominator includes legal actions only. Policy gradient is p-pi,
// no clipping, and illegal action gradient exactly zero. Terminal mode only
// has value loss. Unknown targets return no usable gradient.
func KILPV04SupervisedLoss(p KILPV04Plan, t KILPV04Target, x KILPV04Prediction) (KILPV04LossResult, error) {
	bad := func() (KILPV04LossResult, error) {
		return KILPV04LossResult{Status: "INVALID"}, errors.New("invalid KILPV04 frozen supervised evidence")
	}
	planSHA := KILPV04PlanDigest(p)
	n := len(p.Actions)
	if planSHA == "" || t.Identity != p.Identity || x.Identity != p.Identity || t.PlanSHA != planSHA || x.PlanSHA != planSHA || !kILPV04sha(t.TargetSHA) || KILPV04TargetDigest(t) != t.TargetSHA || t.StateAvailableAt < p.FrozenAt || t.StateAvailableAt > p.Cutoff || len(x.Logits) != n || len(x.ActionOrder) != n || !kILPV04finite(x.Value) || math.Abs(x.Value) > 1 {
		return bad()
	}
	for j, a := range x.ActionOrder {
		if a != p.Actions[j] || !kILPV04finite(x.Logits[j]) {
			return bad()
		}
	}
	if t.VisitKnown && (t.VisitAvailableAt < t.StateAvailableAt || t.VisitAvailableAt > p.Cutoff || t.VisitReceiptSHA == t.StateReceiptSHA) || t.RewardKnown && (t.RewardAvailableAt < t.StateAvailableAt || t.RewardAvailableAt > p.Cutoff || t.RewardReceiptSHA == t.StateReceiptSHA || t.RewardReceiptSHA == t.VisitReceiptSHA || math.Abs(t.Z) > 1) {
		return bad()
	}
	r := KILPV04LossResult{Status: "UNKNOWN_TARGET", Reduction: p.Reduction, PolicyMode: p.PolicyMode, ValueLossKind: p.ValueLoss}
	for _, v := range p.Legal {
		if v {
			r.LegalActions++
		}
	}
	if p.PolicyMode == "TERMINAL_VALUE_ONLY" && t.VisitKnown {
		return bad()
	}
	if p.PolicyMode == "VISIT_POLICY" && t.VisitKnown {
		if len(t.Visits) != n || len(t.Pi) != n {
			return bad()
		}
		var count uint64
		for j, v := range t.Visits {
			if !p.Legal[j] && (v != 0 || t.Pi[j] != 0) || v > KILPV04MaxVisits-count {
				return bad()
			}
			count += v
		}
		if count == 0 {
			return bad()
		}
		for j, v := range t.Visits {
			pi, _ := big.NewRat(int64(v), int64(count)).Float64()
			if t.Pi[j] != pi {
				return bad()
			}
		}
		r.VisitCount = count
	}
	if !t.RewardKnown || p.PolicyMode == "VISIT_POLICY" && !t.VisitKnown {
		return r, nil
	}
	r.GradLogits = make([]float64, n)
	if p.PolicyMode == "VISIT_POLICY" {
		max := math.Inf(-1)
		maxIndex := -1
		for j, l := range x.Logits {
			if p.Legal[j] && l > max {
				max = l
				maxIndex = j
			}
		}
		delta := make([]float64, n)
		// Scale the entire nonmaximum tail before exponentiation. Individual
		// exp(-746) rounds to zero but thousands together are representable.
		minTailDelta := math.Inf(1)
		for j, l := range x.Logits {
			if !p.Legal[j] {
				continue
			}
			d := max - l
			if !kILPV04finite(d) || d < 0 {
				return bad()
			}
			delta[j] = d
			if j != maxIndex && d < minTailDelta {
				minTailDelta = d
			}
		}
		tail := 0.
		if !math.IsInf(minTailDelta, 1) {
			scaled, comp := 0., 0.
			for j, d := range delta {
				if !p.Legal[j] || j == maxIndex {
					continue
				}
				v := math.Exp(-(d - minTailDelta))
				y := v - comp
				next := scaled + y
				comp = (next - scaled) - y
				scaled = next
			}
			if scaled < 1 || !kILPV04finite(scaled) {
				return bad()
			}
			// This is the first conversion of the total tail into its true
			// magnitude. Zero here means the aggregate is below binary64's
			// representable range, not individual-term underflow.
			tail = math.Exp(math.Log(scaled) - minTailDelta)
		}
		sum := 1 + tail
		if sum < 1 || !kILPV04finite(sum) {
			return bad()
		}
		logNorm := math.Log1p(tail)
		// The visit-count ratios are exactly normalized as rationals.
		// CE = logNorm + Σ pi*delta; only one logNorm is needed.
		weighted, weightedComp := 0., 0.
		for j := range x.Logits {
			if !p.Legal[j] {
				continue
			}
			if t.Pi[j] > 0 {
				y := t.Pi[j]*delta[j] - weightedComp
				next := weighted + y
				weightedComp = (next - weighted) - y
				weighted = next
			}
			if j == maxIndex {
				// p-pi = (1-pi) - (1-p), with both complements
				// calculated directly rather than subtracting saturated 1.
				targetComplement, _ := big.NewRat(int64(r.VisitCount-t.Visits[j]), int64(r.VisitCount)).Float64()
				r.GradLogits[j] = targetComplement - tail/sum
			} else {
				r.GradLogits[j] = math.Exp(-delta[j]-logNorm) - t.Pi[j]
			}
		}
		r.PolicyLoss = logNorm + weighted
		if !kILPV04finite(r.PolicyLoss) {
			return bad()
		}
		r.PolicyKnown = true
	}
	// Exact binary64 rationals preserve a weighted quadratic even when the
	// unweighted square would underflow. The raw display explicitly flags
	// such rounding; an unrepresentable nonzero weighted loss or derivative
	// fails closed instead of reporting a measured zero.
	d := new(big.Rat).Sub(new(big.Rat).SetFloat64(x.Value), new(big.Rat).SetFloat64(t.Z))
	raw, gradient := new(big.Rat), new(big.Rat)
	if p.ValueLoss == "MSE" {
		raw.Mul(d, d)
		gradient.Mul(big.NewRat(2, 1), d)
	} else {
		ad := new(big.Rat).Abs(d)
		h := new(big.Rat).SetFloat64(p.HuberDelta)
		if ad.Cmp(h) <= 0 {
			raw.Quo(new(big.Rat).Mul(d, d), big.NewRat(2, 1))
			gradient.Set(d)
		} else {
			raw.Mul(h, new(big.Rat).Sub(ad, new(big.Rat).Quo(h, big.NewRat(2, 1))))
			gradient.Set(h)
			if d.Sign() < 0 {
				gradient.Neg(gradient)
			}
		}
	}
	coeff := new(big.Rat).SetFloat64(p.ValueCoefficient)
	r.RawValueLoss, _ = raw.Float64()
	r.RawValueDisplayUnderflow = r.RawValueLoss == 0 && raw.Sign() != 0
	weightedLoss := new(big.Rat).Mul(raw, coeff)
	weightedGrad := new(big.Rat).Mul(gradient, coeff)
	r.ValueLoss, _ = weightedLoss.Float64()
	r.GradValue, _ = weightedGrad.Float64()
	if r.ValueLoss == 0 && weightedLoss.Sign() != 0 || r.GradValue == 0 && weightedGrad.Sign() != 0 {
		return bad()
	}

	r.TotalLoss = r.PolicyLoss + r.ValueLoss
	if !kILPV04finite(r.ValueLoss) || !kILPV04finite(r.GradValue) || !kILPV04finite(r.TotalLoss) {
		return bad()
	}
	r.ValueKnown = true
	r.Status = "COMPLETE_SYNTHETIC_OBJECTIVE"
	return r, nil
}
