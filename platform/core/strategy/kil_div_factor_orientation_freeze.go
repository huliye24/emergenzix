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

const KILDIV01MaxFactors = 128

type KILDIV01Identity struct {
	Scope, Dataset, Cohort, ExpressionClassSHA, SignedFactorSHA, OrientationVersion string
	ExpressionPolarity                                                              int
}
type KILDIV01Plan struct {
	Identity                                    KILDIV01Identity
	TrainStart, TrainEnd, TrainCutoff, FrozenAt int64
	PreregisteredAt                             int64
	Threshold                                   float64
	ExpectedSupport, MinSupport                 int
	SignRule                                    string
}
type KILDIV01TrainEvidence struct {
	Identity                                     KILDIV01Identity
	Partition, TrainFitSHA, SupportSHA, ProofSHA string
	TrainStart, TrainEnd, AvailableAt            int64
	Planned, Valid                               int
	ICKnown                                      bool
	IC                                           float64
	PlanSHA, PlanReceiptSHA                      string
	PlanReceiptSource, PlanReceiptID             string
	PlanAvailableAt                              int64
}
type KILDIV01Receipt struct {
	identity                KILDIV01Identity
	frozenAt                int64
	sign                    int
	status, digest, planSHA string
	valid, expected         int
	trainIC                 float64
}

func (r KILDIV01Receipt) KILDIV01PlanSHA() string     { return r.planSHA }
func (r KILDIV01Receipt) KILDIV01Digest() string      { return r.digest }
func (r KILDIV01Receipt) KILDIV01Sign() int           { return r.sign }
func (r KILDIV01Receipt) KILDIV01Status() string      { return r.status }
func (r KILDIV01Receipt) KILDIV01Support() (int, int) { return r.valid, r.expected }

type KILDIV01DevValue struct {
	Identity                         KILDIV01Identity
	ReceiptSHA, Partition            string
	EventAt, AvailableAt             int64
	Known                            bool
	RawValue, RawDevScore, RawWeight float64
}
type KILDIV01Term struct {
	Identity                                                      KILDIV01Identity
	ReceiptSHA                                                    string
	Sign                                                          int
	OrientedValue, OrientedDevScore, OrientedWeight, Contribution float64
}
type KILDIV01Report struct {
	Status                           string
	Expected, Observed               int
	CombinationKnown, ActualVerified bool
	Combination                      float64
	Terms                            []KILDIV01Term
}

func KILDIV01id(s string) bool {
	return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s && !strings.ContainsAny(s, "\x00\n\r\t")
}
func KILDIV01sha(s string) bool {
	if len(s) != 64 || s != strings.ToLower(s) || s == strings.Repeat("0", 64) {
		return false
	}
	_, e := hex.DecodeString(s)
	return e == nil
}
func KILDIV01finite(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }
func KILDIV01identity(i KILDIV01Identity) bool {
	return i.Scope == "SYNTHETIC_OFFLINE" && KILDIV01id(i.Dataset) && KILDIV01id(i.Cohort) && KILDIV01id(i.OrientationVersion) && KILDIV01sha(i.ExpressionClassSHA) && KILDIV01sha(i.SignedFactorSHA) && (i.ExpressionPolarity == 1 || i.ExpressionPolarity == -1)
}

// Canonical preregistered rule digest. Caller must bind this plan and an
// independently declared plan-receipt identity/time in the train evidence.
// No authentic external timestamp or receipt authority is asserted here.
func KILDIV01PlanDigest(p KILDIV01Plan) string {
	if !KILDIV01identity(p.Identity) || p.SignRule != "TRAIN_IC_SIGN_STRICT_ABS_THRESHOLD" || p.PreregisteredAt <= 0 || p.PreregisteredAt >= p.TrainStart || p.TrainStart <= 0 || p.TrainEnd <= p.TrainStart || p.TrainCutoff < p.TrainEnd || p.FrozenAt < p.TrainCutoff || !KILDIV01finite(p.Threshold) || p.Threshold < 0 || p.Threshold > 1 || p.ExpectedSupport < 1 || p.ExpectedSupport > 1000000 || p.MinSupport < 2 || p.MinSupport > p.ExpectedSupport {
		return ""
	}
	h := sha256.New()
	num := func(v uint64) { var b [8]byte; binary.BigEndian.PutUint64(b[:], v); h.Write(b[:]) }
	str := func(s string) { num(uint64(len(s))); h.Write([]byte(s)) }
	id := p.Identity
	for _, s := range []string{"KILDIV01-preregister-v1", id.Scope, id.Dataset, id.Cohort, id.ExpressionClassSHA, id.SignedFactorSHA, id.OrientationVersion, p.SignRule} {
		str(s)
	}
	for _, v := range []int64{int64(id.ExpressionPolarity), p.PreregisteredAt, p.TrainStart, p.TrainEnd, p.TrainCutoff, p.FrozenAt, int64(p.ExpectedSupport), int64(p.MinSupport)} {
		num(uint64(v))
	}
	num(math.Float64bits(p.Threshold))
	return hex.EncodeToString(h.Sum(nil))
}

// Canonical receipt binds the declared pre-training availability and bounded
// source/receipt identifier to exactly one plan. A digest is not proof of
// external timestamp authenticity; the caller must obtain that independently.
func KILDIV01PlanReceiptDigest(planSHA, source, receiptID string, availableAt int64) string {
	if !KILDIV01sha(planSHA) || !KILDIV01id(source) || !KILDIV01id(receiptID) || availableAt <= 0 {
		return ""
	}
	h := sha256.New()
	num := func(v uint64) { var b [8]byte; binary.BigEndian.PutUint64(b[:], v); h.Write(b[:]) }
	str := func(s string) { num(uint64(len(s))); h.Write([]byte(s)) }
	for _, s := range []string{"KILDIV01-plan-receipt-v1", planSHA, source, receiptID} {
		str(s)
	}
	num(uint64(availableAt))
	return hex.EncodeToString(h.Sum(nil))
}

// Frozen sign comes only from exact declared TRAIN evidence; no downstream
// labels are accepted by Freeze. The digest binds support/fit/proof, plan,
// identity and all sign-driving values, not authenticity of the caller claim.
func KILDIV01Freeze(p KILDIV01Plan, e KILDIV01TrainEvidence) (KILDIV01Receipt, error) {
	bad := func() (KILDIV01Receipt, error) {
		return KILDIV01Receipt{}, errors.New("invalid KILDIV01 train orientation evidence")
	}
	planSHA := KILDIV01PlanDigest(p)
	if planSHA == "" || e.PlanSHA != planSHA || !KILDIV01sha(e.PlanReceiptSHA) || e.PlanReceiptSHA != KILDIV01PlanReceiptDigest(planSHA, e.PlanReceiptSource, e.PlanReceiptID, e.PlanAvailableAt) || e.PlanReceiptSHA == e.TrainFitSHA || e.PlanReceiptSHA == e.SupportSHA || e.PlanReceiptSHA == e.ProofSHA || e.PlanAvailableAt < p.PreregisteredAt || e.PlanAvailableAt >= p.TrainStart {
		return bad()
	}
	if e.Identity != p.Identity || e.Partition != "TRAIN" || !KILDIV01sha(e.TrainFitSHA) || !KILDIV01sha(e.SupportSHA) || !KILDIV01sha(e.ProofSHA) || e.TrainFitSHA == e.ProofSHA || e.SupportSHA == e.ProofSHA || e.TrainFitSHA == e.SupportSHA || e.TrainStart != p.TrainStart || e.TrainEnd != p.TrainEnd || e.AvailableAt < e.TrainEnd || e.AvailableAt > p.TrainCutoff || e.Planned != p.ExpectedSupport || e.Valid < 0 || e.Valid > e.Planned || !KILDIV01finite(e.IC) || math.Abs(e.IC) > 1 || !e.ICKnown && e.IC != 0 {
		return bad()
	}
	r := KILDIV01Receipt{identity: p.Identity, frozenAt: p.FrozenAt, status: "UNKNOWN", planSHA: planSHA, valid: e.Valid, expected: e.Planned, trainIC: e.IC}
	if e.ICKnown && e.Valid >= p.MinSupport && math.Abs(e.IC) > p.Threshold {
		r.status = "FROZEN_TRAIN_SIGN"
		r.sign = 1
		if e.IC < 0 {
			r.sign = -1
		}
	}
	h := sha256.New()
	num := func(v uint64) { var b [8]byte; binary.BigEndian.PutUint64(b[:], v); h.Write(b[:]) }
	str := func(s string) { num(uint64(len(s))); h.Write([]byte(s)) }
	id := p.Identity
	for _, s := range []string{"KILDIV01-v1", id.Scope, id.Dataset, id.Cohort, id.ExpressionClassSHA, id.SignedFactorSHA, id.OrientationVersion, p.SignRule, e.Partition, e.TrainFitSHA, e.SupportSHA, e.ProofSHA, e.PlanSHA, e.PlanReceiptSHA, e.PlanReceiptSource, e.PlanReceiptID, r.status} {
		str(s)
	}
	for _, v := range []int64{int64(id.ExpressionPolarity), p.TrainStart, p.TrainEnd, p.TrainCutoff, p.FrozenAt, int64(p.ExpectedSupport), int64(p.MinSupport), e.PlanAvailableAt, e.AvailableAt, int64(e.Valid), int64(r.sign)} {
		num(uint64(v))
	}
	num(math.Float64bits(p.Threshold))
	num(math.Float64bits(e.IC))
	if e.ICKnown {
		num(1)
	} else {
		num(0)
	}
	r.digest = hex.EncodeToString(h.Sum(nil))
	return r, nil
}

// Apply a frozen sign to both the raw factor and its raw coefficient. This
// preserves the combination (s*x)*(s*w)=x*w. Raw development score receives
// the same sign but never changes it. Sign-equivalent expression classes
// may be compared in separate runs, never counted twice in a combination.
func KILDIV01Apply(receipts []KILDIV01Receipt, values []KILDIV01DevValue, decisionCutoff int64) (KILDIV01Report, error) {
	bad := func() (KILDIV01Report, error) {
		return KILDIV01Report{Status: "INVALID"}, errors.New("invalid KILDIV01 frozen development combination")
	}
	n := len(receipts)
	if n < 1 || n > KILDIV01MaxFactors || len(values) > n || decisionCutoff <= 0 {
		return bad()
	}
	by := map[string]KILDIV01Receipt{}
	classes := map[string]bool{}
	base := receipts[0].identity
	for _, r := range receipts {
		if !KILDIV01identity(r.identity) || !KILDIV01sha(r.digest) || !KILDIV01sha(r.planSHA) || r.frozenAt >= decisionCutoff || r.frozenAt <= 0 || r.identity.Dataset != base.Dataset || r.identity.Cohort != base.Cohort || r.identity.OrientationVersion != base.OrientationVersion || classes[r.identity.ExpressionClassSHA] || (r.status == "FROZEN_TRAIN_SIGN" && (r.sign != 1 && r.sign != -1)) || (r.status != "FROZEN_TRAIN_SIGN" && (r.status != "UNKNOWN" || r.sign != 0)) {
			return bad()
		}
		if _, ok := by[r.identity.SignedFactorSHA]; ok {
			return bad()
		}
		by[r.identity.SignedFactorSHA] = r
		classes[r.identity.ExpressionClassSHA] = true
	}
	r := KILDIV01Report{Status: "UNKNOWN", Expected: n}
	seen := map[string]bool{}
	sum := new(big.Rat)
	terms := []KILDIV01Term{}
	var event int64
	for _, v := range values {
		f, ok := by[v.Identity.SignedFactorSHA]
		if !ok || seen[v.Identity.SignedFactorSHA] || v.Identity != f.identity || v.ReceiptSHA != f.digest || v.Partition != "DEVELOPMENT" || v.EventAt <= f.frozenAt || v.EventAt > decisionCutoff {
			return bad()
		}
		seen[v.Identity.SignedFactorSHA] = true
		if event == 0 {
			event = v.EventAt
		} else if event != v.EventAt {
			return bad()
		}
		if !v.Known {
			if v.AvailableAt != 0 || v.RawValue != 0 || v.RawDevScore != 0 || v.RawWeight != 0 {
				return bad()
			}
			continue
		}
		if v.AvailableAt < v.EventAt || v.AvailableAt > decisionCutoff || !KILDIV01finite(v.RawValue) || !KILDIV01finite(v.RawDevScore) || !KILDIV01finite(v.RawWeight) {
			return bad()
		}
		r.Observed++
		if f.sign == 0 {
			continue
		}
		s := float64(f.sign)
		a, b := s*v.RawValue, s*v.RawWeight
		prod := new(big.Rat).Mul(new(big.Rat).SetFloat64(a), new(big.Rat).SetFloat64(b))
		display, _ := prod.Float64()
		if !KILDIV01finite(display) || display == 0 && prod.Sign() != 0 {
			return bad()
		}
		sum.Add(sum, prod)
		terms = append(terms, KILDIV01Term{v.Identity, v.ReceiptSHA, f.sign, a, s * v.RawDevScore, b, display})
	}
	if len(terms) != n {
		return r, nil
	}
	v, _ := sum.Float64()
	if !KILDIV01finite(v) || v == 0 && sum.Sign() != 0 {
		return bad()
	}
	sort.Slice(terms, func(i, j int) bool { return terms[i].Identity.SignedFactorSHA < terms[j].Identity.SignedFactorSHA })
	r.Status = "COMPLETE_SYNTHETIC_FROZEN_SIGN"
	r.CombinationKnown = true
	r.Combination = v
	r.Terms = terms
	return r, nil
}
