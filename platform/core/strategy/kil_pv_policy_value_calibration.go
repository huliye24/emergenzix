package strategy

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"math"
	"math/big"
	"sort"
	"strings"
)

const KILPV06MaxRows = 4096
const KILPV06MaxActions = 4096
const KILPV06MaxWork = 1000000
const KILPV06MaxMass uint64 = 1000000000000

type KILPV06Identity struct{ Scope, DatasetSHA, CohortSHA, PolicySHA, RewardSHA, EvaluatorSHA, ActionSchemaSHA string }
type KILPV06Plan struct {
	Identity                    KILPV06Identity
	FrozenAt, Cutoff            int64
	ExpectedIDs                 []string
	Actions                     []string
	BinEdges                    []float64
	MinValue, MinPolicy, MinBin int
	ConstantBaseline            float64
}
type KILPV06Row struct {
	Identity                                                                                    KILPV06Identity
	PlanSHA, ID, StateSHA, PredictionSHA, RewardReceiptSHA, VisitReceiptSHA, ReceiptSHA, Status string
	EventAt, PredictionAvailableAt, RewardAvailableAt, VisitAvailableAt, AvailableAt            int64
	ValueKnown, RewardKnown, PriorKnown, TargetKnown                                            bool
	Prediction, Reward                                                                          float64
	Legal                                                                                       []bool
	PriorMass, VisitMass                                                                        []uint64
}
type KILPV06Bin struct {
	Lower, Upper                float64
	Count                       int
	Defined                     bool
	PredictedMean, ObservedMean float64
}
type KILPV06PolicyRow struct {
	ID, Status                                       string
	Legal, IllegalActions, ZeroSupport               int
	Known, Infinite                                  bool
	CrossEntropy, KL, UniformCrossEntropy, UniformKL float64
}
type KILPV06Report struct {
	Status, ValueStatus, PolicyStatus                                                                                                                             string
	Expected, Received, Missing, Failed, Unknown, ValidValue, ValidPolicy, FinitePolicy, InfinitePolicy, IllegalActions, ZeroSupport, MissingValue, MissingPolicy int
	ValueKnown, PolicyKnown, PolicyInfinite, ActualVerified                                                                                                       bool
	MAE, RMSE, Bias, ConstantMAE, ConstantRMSE, ConstantBias, CrossEntropy, KL, UniformCrossEntropy, UniformKL                                                    float64
	Bins                                                                                                                                                          []KILPV06Bin
	Policies                                                                                                                                                      []KILPV06PolicyRow
}

func kILPV06id(s string) bool {
	return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s && !strings.ContainsAny(s, "\x00\n\r\t")
}
func kILPV06sha(s string) bool {
	if len(s) != 64 || s != strings.ToLower(s) || s == strings.Repeat("0", 64) {
		return false
	}
	_, e := hex.DecodeString(s)
	return e == nil
}
func kILPV06finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
func kILPV06identity(i KILPV06Identity) bool {
	return i.Scope == "SYNTHETIC_DEVELOPMENT_ONLY" && kILPV06sha(i.DatasetSHA) && kILPV06sha(i.CohortSHA) && kILPV06sha(i.PolicySHA) && kILPV06sha(i.RewardSHA) && kILPV06sha(i.EvaluatorSHA) && kILPV06sha(i.ActionSchemaSHA)
}
func kILPV06hash(domain string, ss []string, ns []uint64) string {
	h := sha256.New()
	num := func(v uint64) { var b [8]byte; binary.BigEndian.PutUint64(b[:], v); h.Write(b[:]) }
	str := func(s string) { num(uint64(len(s))); h.Write([]byte(s)) }
	str(domain)
	num(uint64(len(ss)))
	for _, s := range ss {
		str(s)
	}
	num(uint64(len(ns)))
	for _, v := range ns {
		num(v)
	}
	return hex.EncodeToString(h.Sum(nil))
}
func KILPV06ActionSchemaDigest(a []string) string {
	if len(a) < 1 || len(a) > KILPV06MaxActions {
		return ""
	}
	seen := map[string]bool{}
	for _, s := range a {
		if !kILPV06id(s) || seen[s] {
			return ""
		}
		seen[s] = true
	}
	return kILPV06hash("KILPV06-action-v1", a, nil)
}
func KILPV06PlanDigest(p KILPV06Plan) string {
	n := len(p.ExpectedIDs)
	if !kILPV06identity(p.Identity) || p.FrozenAt <= 0 || p.Cutoff < p.FrozenAt || n < 1 || n > KILPV06MaxRows || len(p.Actions) < 1 || len(p.Actions) > KILPV06MaxWork/n || KILPV06ActionSchemaDigest(p.Actions) != p.Identity.ActionSchemaSHA || len(p.BinEdges) < 2 || len(p.BinEdges) > 129 || p.MinValue < 1 || p.MinValue > n || p.MinPolicy < 1 || p.MinPolicy > n || p.MinBin < 1 || p.MinBin > n || !kILPV06finite(p.ConstantBaseline) || math.Abs(p.ConstantBaseline) > 1 {
		return ""
	}
	ids := append([]string(nil), p.ExpectedIDs...)
	sort.Strings(ids)
	for j, s := range ids {
		if !kILPV06id(s) || j > 0 && ids[j-1] == s {
			return ""
		}
	}
	ns := []uint64{uint64(p.FrozenAt), uint64(p.Cutoff), uint64(p.MinValue), uint64(p.MinPolicy), uint64(p.MinBin), math.Float64bits(p.ConstantBaseline)}
	for j, x := range p.BinEdges {
		if !kILPV06finite(x) || j > 0 && x <= p.BinEdges[j-1] {
			return ""
		}
		ns = append(ns, math.Float64bits(x))
	}
	if p.BinEdges[0] != -1 || p.BinEdges[len(p.BinEdges)-1] != 1 {
		return ""
	}
	id := p.Identity
	ss := []string{id.Scope, id.DatasetSHA, id.CohortSHA, id.PolicySHA, id.RewardSHA, id.EvaluatorSHA, id.ActionSchemaSHA}
	ss = append(ss, ids...)
	return kILPV06hash("KILPV06-plan-v1", ss, ns)
}

// Frozen caller-defined probability masses are normalized exactly by their
// positive integer totals (not inferred from labels or actual model weights).
// Content digest binds all observed fields; external receipts are not authenticated.
func KILPV06RowDigest(r KILPV06Row) string {
	if !kILPV06identity(r.Identity) || !kILPV06sha(r.PlanSHA) || !kILPV06id(r.ID) || !kILPV06sha(r.StateSHA) || r.EventAt <= 0 || r.AvailableAt < r.EventAt || !kILPV06finite(r.Prediction) || !kILPV06finite(r.Reward) || math.Abs(r.Prediction) > 1 || math.Abs(r.Reward) > 1 || len(r.Legal) > KILPV06MaxActions {
		return ""
	}
	if r.Status != "VALID" && r.Status != "FAILED" && r.Status != "UNKNOWN" {
		return ""
	}
	if r.Status != "VALID" && (r.RewardKnown || r.TargetKnown) {
		return ""
	}
	if !r.ValueKnown && r.Prediction != 0 || !r.RewardKnown && r.Reward != 0 || !r.PriorKnown && len(r.PriorMass) != 0 || !r.TargetKnown && len(r.VisitMass) != 0 {
		return ""
	}
	if r.PriorKnown && len(r.PriorMass) != len(r.Legal) || r.TargetKnown && len(r.VisitMass) != len(r.Legal) {
		return ""
	}
	hasPred := r.ValueKnown || r.PriorKnown
	if hasPred && (!kILPV06sha(r.PredictionSHA) || r.PredictionAvailableAt < r.EventAt) || !hasPred && (r.PredictionSHA != "" || r.PredictionAvailableAt != 0) {
		return ""
	}
	if r.RewardKnown && (!kILPV06sha(r.RewardReceiptSHA) || r.RewardAvailableAt < r.PredictionAvailableAt || r.RewardAvailableAt < r.EventAt) || !r.RewardKnown && (r.RewardReceiptSHA != "" || r.RewardAvailableAt != 0) {
		return ""
	}
	if r.TargetKnown && (!kILPV06sha(r.VisitReceiptSHA) || r.VisitAvailableAt < r.PredictionAvailableAt || r.VisitAvailableAt < r.EventAt) || !r.TargetKnown && (r.VisitReceiptSHA != "" || r.VisitAvailableAt != 0) {
		return ""
	}
	if r.PredictionSHA != "" && (r.PredictionSHA == r.RewardReceiptSHA || r.PredictionSHA == r.VisitReceiptSHA) || r.RewardReceiptSHA != "" && r.RewardReceiptSHA == r.VisitReceiptSHA {
		return ""
	}
	latest := r.EventAt
	for _, v := range []int64{r.PredictionAvailableAt, r.RewardAvailableAt, r.VisitAvailableAt} {
		if v > latest {
			latest = v
		}
	}
	if latest != r.AvailableAt {
		return ""
	}
	ns := []uint64{uint64(r.EventAt), uint64(r.PredictionAvailableAt), uint64(r.RewardAvailableAt), uint64(r.VisitAvailableAt), uint64(r.AvailableAt), math.Float64bits(r.Prediction), math.Float64bits(r.Reward), uint64(len(r.Legal))}
	for _, b := range []bool{r.ValueKnown, r.RewardKnown, r.PriorKnown, r.TargetKnown} {
		if b {
			ns = append(ns, 1)
		} else {
			ns = append(ns, 0)
		}
	}
	for _, b := range r.Legal {
		if b {
			ns = append(ns, 1)
		} else {
			ns = append(ns, 0)
		}
	}
	for _, a := range [][]uint64{r.PriorMass, r.VisitMass} {
		ns = append(ns, uint64(len(a)))
		for _, v := range a {
			if v > KILPV06MaxMass {
				return ""
			}
			ns = append(ns, v)
		}
	}
	id := r.Identity
	return kILPV06hash("KILPV06-row-v1", []string{id.Scope, id.DatasetSHA, id.CohortSHA, id.PolicySHA, id.RewardSHA, id.EvaluatorSHA, id.ActionSchemaSHA, r.PlanSHA, r.ID, r.StateSHA, r.PredictionSHA, r.RewardReceiptSHA, r.VisitReceiptSHA, r.Status}, ns)
}
func kILPV06rat(v float64) *big.Rat { return new(big.Rat).SetFloat64(v) }
func kILPV06display(r *big.Rat, sqrt bool) (float64, bool) {
	var v float64
	if sqrt {
		if r.Sign() < 0 {
			return 0, false
		}
		x := new(big.Float).SetPrec(256).SetRat(r)
		x.Sqrt(x)
		v, _ = x.Float64()
	} else {
		v, _ = r.Float64()
	}
	return v, kILPV06finite(v) && (v != 0 || r.Sign() == 0)
}
func kILPV06accum(a, b, c *big.Rat, pred, obs float64) {
	d := new(big.Rat).Sub(kILPV06rat(pred), kILPV06rat(obs))
	a.Add(a, new(big.Rat).Abs(d))
	b.Add(b, new(big.Rat).Mul(d, d))
	c.Add(c, d)
}
func kILPV06avg(a, b, c *big.Rat, n int) (mae, rmse, bias float64, ok bool) {
	d := big.NewRat(int64(n), 1)
	if mae, ok = kILPV06display(new(big.Rat).Quo(a, d), false); !ok {
		return
	}
	if rmse, ok = kILPV06display(new(big.Rat).Quo(b, d), true); !ok {
		return
	}
	bias, ok = kILPV06display(new(big.Rat).Quo(c, d), false)
	return
}
func kILPV06logFraction(v, total uint64) float64 {
	if v > total/2 {
		return math.Log1p(-float64(total-v) / float64(total))
	}
	return math.Log(float64(v) / float64(total))
}
func kILPV06klTerm(q, p *big.Rat) float64 {
	if q.Sign() == 0 {
		v, _ := p.Float64()
		return v
	}
	u := new(big.Rat).Quo(new(big.Rat).Sub(q, p), p)
	x, _ := u.Float64()
	pv, _ := p.Float64()
	qv, _ := q.Float64()
	if math.Abs(x) < 1e-4 {
		return pv * x * x * (.5 + x*(-1./6+x*(1./12+x*(-1./20+x/30))))
	}
	return qv*math.Log1p(x) - (qv - pv)
}
func kILPV06policy(r KILPV06Row) (KILPV06PolicyRow, bool) {
	q := KILPV06PolicyRow{ID: r.ID, Status: "UNKNOWN_POLICY"}
	if !r.PriorKnown || !r.TargetKnown {
		return q, true
	}
	var a, b uint64
	for j, legal := range r.Legal {
		v, w := r.PriorMass[j], r.VisitMass[j]
		if v > KILPV06MaxMass-a || w > KILPV06MaxMass-b {
			return q, false
		}
		a += v
		b += w
		if legal {
			q.Legal++
		} else if v != 0 || w != 0 {
			q.IllegalActions++
		}
	}
	if q.IllegalActions > 0 {
		q.Status = "UNKNOWN_ILLEGAL_SUPPORT"
		return q, true
	}
	if q.Legal == 0 || a == 0 || b == 0 {
		return q, true
	}
	q.UniformCrossEntropy = math.Log(float64(q.Legal))
	uniform := big.NewRat(1, int64(q.Legal))
	for j, legal := range r.Legal {
		if !legal {
			continue
		}
		pv, tv := r.PriorMass[j], r.VisitMass[j]
		t := big.NewRat(int64(tv), int64(b))
		q.UniformKL += kILPV06klTerm(t, uniform)
		if pv == 0 && tv > 0 {
			q.ZeroSupport++
			continue
		}
		if pv == 0 {
			continue
		}
		if tv > 0 {
			tf, _ := t.Float64()
			q.CrossEntropy -= tf * kILPV06logFraction(pv, a)
		}
		prior := big.NewRat(int64(pv), int64(a))
		q.KL += kILPV06klTerm(t, prior)
	}
	if q.ZeroSupport > 0 {
		q.Status = "INFINITE_ZERO_PRIOR_SUPPORT"
		q.Infinite = true
		q.CrossEntropy = 0
		q.KL = 0
		return q, true
	}
	if !kILPV06finite(q.CrossEntropy) || !kILPV06finite(q.KL) || q.KL < 0 || !kILPV06finite(q.UniformKL) || q.UniformKL < 0 {
		return q, false
	}
	q.Status = "KNOWN_FINITE_POLICY"
	q.Known = true
	return q, true
}

// Descriptive development calibration only. Value and policy denominators
// are distinct; failed/missing rows remain visible. Infinite support failure
// is explicit and never silently excluded from a finite aggregate.
func KILPV06Calibrate(p KILPV06Plan, rows []KILPV06Row) (KILPV06Report, error) {
	bad := func() (KILPV06Report, error) {
		return KILPV06Report{Status: "INVALID"}, errors.New("invalid KILPV06 frozen development cohort")
	}
	ps := KILPV06PlanDigest(p)
	if ps == "" || len(rows) > KILPV06MaxRows || len(rows) > 0 && len(p.Actions) > KILPV06MaxWork/len(rows) {
		return bad()
	}
	expected := map[string]bool{}
	for _, s := range p.ExpectedIDs {
		expected[s] = true
	}
	by := map[string]KILPV06Row{}
	states, receipts, componentProofs := map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, r := range rows {
		if r.AvailableAt > p.Cutoff {
			continue
		}
		if !expected[r.ID] || r.Identity != p.Identity || r.PlanSHA != ps || r.EventAt < p.FrozenAt || len(r.Legal) != len(p.Actions) || !kILPV06sha(r.ReceiptSHA) || KILPV06RowDigest(r) != r.ReceiptSHA || states[r.StateSHA] || receipts[r.ReceiptSHA] {
			return bad()
		}
		if _, ok := by[r.ID]; ok {
			return bad()
		}
		states[r.StateSHA] = true
		receipts[r.ReceiptSHA] = true
		for _, proof := range []string{r.PredictionSHA, r.RewardReceiptSHA, r.VisitReceiptSHA} {
			if proof == "" {
				continue
			}
			if componentProofs[proof] || receipts[proof] {
				return bad()
			}
			componentProofs[proof] = true
		}
		if componentProofs[r.ReceiptSHA] {
			return bad()
		}
		by[r.ID] = r
	}
	out := KILPV06Report{Status: "SYNTHETIC_DEVELOPMENT_DIAGNOSTIC", ValueStatus: "UNKNOWN_INSUFFICIENT_VALUE_SUPPORT", PolicyStatus: "UNKNOWN_INSUFFICIENT_POLICY_SUPPORT", Expected: len(expected), Received: len(by), Missing: len(expected) - len(by)}
	for j := 1; j < len(p.BinEdges); j++ {
		out.Bins = append(out.Bins, KILPV06Bin{Lower: p.BinEdges[j-1], Upper: p.BinEdges[j]})
	}
	pred, obs := make([]big.Rat, len(out.Bins)), make([]big.Rat, len(out.Bins))
	var a, b, c, ba, bb, bc big.Rat
	ids := append([]string(nil), p.ExpectedIDs...)
	sort.Strings(ids)
	for _, id := range ids {
		r, ok := by[id]
		if !ok {
			out.Policies = append(out.Policies, KILPV06PolicyRow{ID: id, Status: "MISSING"})
			continue
		}
		if r.Status == "FAILED" {
			out.Failed++
			out.Policies = append(out.Policies, KILPV06PolicyRow{ID: id, Status: "FAILED"})
			continue
		}
		if r.Status == "UNKNOWN" {
			out.Unknown++
			out.Policies = append(out.Policies, KILPV06PolicyRow{ID: id, Status: "UNKNOWN_ROW"})
			continue
		}
		if r.ValueKnown && r.RewardKnown {
			out.ValidValue++
			kILPV06accum(&a, &b, &c, r.Prediction, r.Reward)
			kILPV06accum(&ba, &bb, &bc, p.ConstantBaseline, r.Reward)
			j := sort.Search(len(out.Bins), func(j int) bool { return r.Prediction < out.Bins[j].Upper || j == len(out.Bins)-1 })
			out.Bins[j].Count++
			pred[j].Add(&pred[j], kILPV06rat(r.Prediction))
			obs[j].Add(&obs[j], kILPV06rat(r.Reward))
		}
		q, ok := kILPV06policy(r)
		if !ok {
			return bad()
		}
		out.Policies = append(out.Policies, q)
		out.IllegalActions += q.IllegalActions
		out.ZeroSupport += q.ZeroSupport
		if q.Known || q.Infinite {
			out.ValidPolicy++
			out.UniformCrossEntropy += q.UniformCrossEntropy
			out.UniformKL += q.UniformKL
			if q.Infinite {
				out.InfinitePolicy++
			} else {
				out.FinitePolicy++
				out.CrossEntropy += q.CrossEntropy
				out.KL += q.KL
			}
		}
	}
	out.MissingValue = out.Expected - out.ValidValue
	out.MissingPolicy = out.Expected - out.ValidPolicy
	if out.ValidValue >= p.MinValue {
		var ok bool
		out.MAE, out.RMSE, out.Bias, ok = kILPV06avg(&a, &b, &c, out.ValidValue)
		if !ok {
			return bad()
		}
		out.ConstantMAE, out.ConstantRMSE, out.ConstantBias, ok = kILPV06avg(&ba, &bb, &bc, out.ValidValue)
		if !ok {
			return bad()
		}
		out.ValueKnown = true
		out.ValueStatus = "KNOWN_OBSERVED_SUBSET"
	}
	for j := range out.Bins {
		v := &out.Bins[j]
		if v.Count >= p.MinBin {
			d := big.NewRat(int64(v.Count), 1)
			var ok bool
			v.PredictedMean, ok = kILPV06display(new(big.Rat).Quo(&pred[j], d), false)
			if !ok {
				return bad()
			}
			v.ObservedMean, ok = kILPV06display(new(big.Rat).Quo(&obs[j], d), false)
			if !ok {
				return bad()
			}
			v.Defined = true
		}
	}
	if out.ValidPolicy >= p.MinPolicy {
		out.UniformCrossEntropy /= float64(out.ValidPolicy)
		out.UniformKL /= float64(out.ValidPolicy)
		if out.InfinitePolicy > 0 {
			out.PolicyInfinite = true
			out.PolicyStatus = "INFINITE_ZERO_PRIOR_SUPPORT"
			out.CrossEntropy = 0
			out.KL = 0
		} else {
			out.CrossEntropy /= float64(out.ValidPolicy)
			out.KL /= float64(out.ValidPolicy)
			out.PolicyKnown = true
			out.PolicyStatus = "KNOWN_OBSERVED_SUBSET"
		}
	} else {
		out.CrossEntropy = 0
		out.KL = 0
		out.UniformCrossEntropy = 0
		out.UniformKL = 0
		if out.InfinitePolicy > 0 {
			out.PolicyInfinite = true
			out.PolicyStatus = "UNKNOWN_LOW_SUPPORT_WITH_INFINITE_ROW"
		}
	}
	return out, nil
}
