package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math"
)

const (
	KILSN11MaxTrials       = 100000
	KILSN11Unknown         = "UNKNOWN"
	KILSN11Invalid         = "INVALID"
	KILSN11BudgetExhausted = "BUDGET_EXHAUSTED"
	KILSN11NoAdvantage     = "NO_DEMONSTRATED_ADVANTAGE"
	KILSN11FurtherResearch = "ELIGIBLE_FOR_FURTHER_RESEARCH_ONLY"
)

type KILSN11Protocol struct {
	SearchFamilySHA, NullProtocolSHA, DevelopmentSHA, SealedOOSSHA    string
	CostEvaluatorSHA, RiskEvaluatorSHA, StabilityProtocolSHA          string
	MetricID, ComparatorID                                            string
	TrialBudget, NullBudget                                           int
	MaxNullP, MinOOSLift, MinOOSLower, MaxCost, MaxRisk, MinStability float64
}
type KILSN11FrozenProtocol struct {
	ID       string
	Protocol KILSN11Protocol
}

// KILSN11Binding is a caller-declared, content-addressed receipt linkage,
// not cryptographic authentication of execution. OOSReceiptSHA binds cost,
// risk or stability evidence to the same exact OOS receipt; other roles
// leave it empty.
type KILSN11Binding struct {
	ProtocolID, SearchFamilySHA, DatasetSHA, ReceiptSHA, OOSReceiptSHA string
}

type KILSN11Evidence struct {
	TrialPresent                                             bool
	TrialBinding, NullBinding, OOSBinding                    KILSN11Binding
	CostBinding, RiskBinding, StabilityBinding               KILSN11Binding
	ProtocolID                                               string
	TrialsSpent, TrialsComplete, NullComplete                int
	NullPresent, NullValid                                   bool
	NullProtocolSHA                                          string
	NullP                                                    float64
	DevLiftPresent                                           bool
	DevLift                                                  float64 // descriptive only, not part of the OOS decision
	OOSPresent, OOSIndependent, OOSMatched                   bool
	SealedOOSSHA, MetricID, ComparatorID                     string
	OOSLift, OOSLower, OOSUpper                              float64
	CostPresent, RiskPresent, StabilityPresent               bool
	CostEvaluatorSHA, RiskEvaluatorSHA, StabilityProtocolSHA string
	Cost, Risk, Stability                                    float64
}
type KILSN11Receipt struct {
	ProtocolID, Status, Reason                                              string
	ExpectedTrials, TrialsSpent, TrialsComplete, ExpectedNull, NullComplete int
	// Explicit known flags distinguish missing count evidence from zero.
	TrialsKnown, NullCountKnown bool
	// Retain validated present evidence even when another gate is missing.
	CompleteEvidence      bool
	Evidence              KILSN11Evidence
	Failures              []string
	SealedRetunePermitted bool // always false
}

func KILSN11finite(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }
func KILSN11sha(s string) bool {
	if len(s) != 64 {
		return false
	}
	nonzero := false
	for _, c := range s {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return false
		}
		nonzero = nonzero || c != '0'
	}
	return nonzero
}
func KILSN11id(s string) bool {
	if len(s) == 0 || len(s) > 256 {
		return false
	}
	for _, c := range s {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == ':' || c == '_' || c == '.' || c == '-' || c == '/') {
			return false
		}
	}
	return true
}

// KILSN11Freeze binds a complete predeclared synthetic protocol to one
// deterministic identity. It does not authenticate hashes or empirical data.
func KILSN11Freeze(p KILSN11Protocol) (KILSN11FrozenProtocol, error) {
	bad := func() (KILSN11FrozenProtocol, error) {
		return KILSN11FrozenProtocol{}, errors.New("INVALID: unfrozen or malformed low-SNR protocol")
	}
	for _, s := range []string{p.SearchFamilySHA, p.NullProtocolSHA, p.DevelopmentSHA, p.SealedOOSSHA, p.CostEvaluatorSHA, p.RiskEvaluatorSHA, p.StabilityProtocolSHA} {
		if !KILSN11sha(s) {
			return bad()
		}
	}
	if p.DevelopmentSHA == p.SealedOOSSHA || !KILSN11id(p.MetricID) || !KILSN11id(p.ComparatorID) || p.TrialBudget <= 0 || p.TrialBudget > KILSN11MaxTrials || p.NullBudget <= 0 || p.NullBudget > KILSN11MaxTrials {
		return bad()
	}
	for _, x := range []float64{p.MaxNullP, p.MinOOSLift, p.MinOOSLower, p.MaxCost, p.MaxRisk, p.MinStability} {
		if !KILSN11finite(x) {
			return bad()
		}
	}
	if p.MaxNullP <= 0 || p.MaxNullP >= 1 || p.MinOOSLift <= 0 || p.MinOOSLower <= 0 ||
		p.MaxCost < 0 || p.MaxRisk < 0 || p.MinStability <= 0 || p.MinStability > 1 {
		return bad()
	}
	// Canonicalize signed zero for the nonnegative cost and risk caps.
	if p.MaxCost == 0 {
		p.MaxCost = 0
	}
	if p.MaxRisk == 0 {
		p.MaxRisk = 0
	}
	payload, err := json.Marshal(struct {
		Schema   string
		Protocol KILSN11Protocol
	}{"KIL-SN11/v1", p})
	if err != nil {
		return bad()
	}
	h := sha256.Sum256(payload)
	return KILSN11FrozenProtocol{ID: hex.EncodeToString(h[:]), Protocol: p}, nil
}

// KILSN11Decide consumes only caller-supplied frozen evidence. The
// Independent/Matched/Valid flags are evidence assertions, not proof that
// a real independent reviewer or calibration procedure has accepted them.
// No budget continuation, sealed tuning, score selection or live authority.
func KILSN11Decide(frozen KILSN11FrozenProtocol, e KILSN11Evidence) (KILSN11Receipt, error) {
	invalid := func(s string) (KILSN11Receipt, error) {
		return KILSN11Receipt{Status: KILSN11Invalid, Reason: s}, errors.New(s)
	}
	check, err := KILSN11Freeze(frozen.Protocol)
	if err != nil || check.ID != frozen.ID {
		return invalid("frozen protocol conflict")
	}
	p := check.Protocol
	// Validate even unbound counts before projecting any denominators.
	if e.TrialsSpent < 0 || e.TrialsComplete < 0 || e.TrialsSpent > p.TrialBudget || e.TrialsComplete > e.TrialsSpent || e.NullComplete < 0 || e.NullComplete > p.NullBudget ||
		(!e.TrialPresent && (e.TrialsSpent != 0 || e.TrialsComplete != 0 || e.DevLiftPresent)) || (!e.NullPresent && e.NullComplete != 0) {
		return invalid("inconsistent or unmarked evidence budget")
	}
	r := KILSN11Receipt{ProtocolID: check.ID, ExpectedTrials: p.TrialBudget, ExpectedNull: p.NullBudget}
	stop := func(status, reason string) (KILSN11Receipt, error) {
		r.Status, r.Reason = status, reason
		return r, nil
	}
	if e.ProtocolID == "" {
		return stop(KILSN11Unknown, "missing protocol binding")
	}
	if e.ProtocolID != check.ID {
		return invalid("evidence protocol mismatch")
	}
	r.Evidence.ProtocolID = check.ID

	// A distinct receipt per evidence class; linked OOS identities are
	// explicit, so a standalone metric or reused digest cannot fill a gate.
	seen := make(map[string]bool, 6)
	bound := func(b KILSN11Binding, dataset, oosReceipt string) bool {
		if b.ProtocolID != check.ID || b.SearchFamilySHA != p.SearchFamilySHA || b.DatasetSHA != dataset || b.OOSReceiptSHA != oosReceipt || !KILSN11sha(b.ReceiptSHA) || seen[b.ReceiptSHA] {
			return false
		}
		seen[b.ReceiptSHA] = true
		return true
	}
	addFailure := func(ok bool, reason string) {
		if !ok {
			r.Failures = append(r.Failures, reason)
		}
	}

	if e.TrialPresent {
		if !bound(e.TrialBinding, p.DevelopmentSHA, "") {
			return invalid("trial count receipt binding mismatch")
		}
		r.TrialsKnown = true
		r.TrialsSpent, r.TrialsComplete = e.TrialsSpent, e.TrialsComplete
		r.Evidence.TrialPresent = true
		r.Evidence.TrialBinding = e.TrialBinding
		r.Evidence.TrialsSpent, r.Evidence.TrialsComplete = e.TrialsSpent, e.TrialsComplete
		if e.DevLiftPresent {
			if !KILSN11finite(e.DevLift) {
				return invalid("invalid development diagnostic")
			}
			r.Evidence.DevLiftPresent, r.Evidence.DevLift = true, e.DevLift
		}
	}
	if e.NullPresent {
		if e.NullProtocolSHA != p.NullProtocolSHA || !bound(e.NullBinding, p.DevelopmentSHA, "") {
			return invalid("null receipt binding mismatch")
		}
		if !KILSN11finite(e.NullP) || e.NullP < 0 || e.NullP > 1 {
			return invalid("invalid null probability")
		}
		r.NullCountKnown = true
		r.NullComplete = e.NullComplete
		r.Evidence.NullBinding = e.NullBinding
		r.Evidence.NullPresent, r.Evidence.NullValid = e.NullPresent, e.NullValid
		r.Evidence.NullComplete, r.Evidence.NullProtocolSHA, r.Evidence.NullP = e.NullComplete, e.NullProtocolSHA, e.NullP
		if e.NullValid && e.NullComplete == p.NullBudget {
			addFailure(e.NullP <= p.MaxNullP, "null calibration not passed")
		}
	}
	if e.OOSPresent {
		if e.SealedOOSSHA != p.SealedOOSSHA || e.MetricID != p.MetricID || e.ComparatorID != p.ComparatorID || !bound(e.OOSBinding, p.SealedOOSSHA, "") {
			return invalid("OOS receipt binding mismatch")
		}
		if !KILSN11finite(e.OOSLift) || !KILSN11finite(e.OOSLower) || !KILSN11finite(e.OOSUpper) || e.OOSLower > e.OOSLift || e.OOSUpper < e.OOSLift {
			return invalid("invalid OOS effect/uncertainty")
		}
		r.Evidence.OOSPresent, r.Evidence.OOSIndependent, r.Evidence.OOSMatched = e.OOSPresent, e.OOSIndependent, e.OOSMatched
		r.Evidence.OOSBinding = e.OOSBinding
		r.Evidence.SealedOOSSHA, r.Evidence.MetricID, r.Evidence.ComparatorID = e.SealedOOSSHA, e.MetricID, e.ComparatorID
		r.Evidence.OOSLift, r.Evidence.OOSLower, r.Evidence.OOSUpper = e.OOSLift, e.OOSLower, e.OOSUpper
		if e.OOSIndependent && e.OOSMatched {
			addFailure(e.OOSLift >= p.MinOOSLift, "OOS effect below floor")
			addFailure(e.OOSLower >= p.MinOOSLower, "OOS uncertainty bound below floor")
		}
	}
	if e.CostPresent {
		if !e.OOSPresent || e.CostEvaluatorSHA != p.CostEvaluatorSHA || !bound(e.CostBinding, p.SealedOOSSHA, e.OOSBinding.ReceiptSHA) || !KILSN11finite(e.Cost) || e.Cost < 0 {
			return invalid("invalid cost receipt binding or value")
		}
		r.Evidence.CostPresent, r.Evidence.CostBinding, r.Evidence.CostEvaluatorSHA, r.Evidence.Cost = true, e.CostBinding, e.CostEvaluatorSHA, e.Cost
		addFailure(e.Cost <= p.MaxCost, "cost exceeds cap")
	}
	if e.RiskPresent {
		if !e.OOSPresent || e.RiskEvaluatorSHA != p.RiskEvaluatorSHA || !bound(e.RiskBinding, p.SealedOOSSHA, e.OOSBinding.ReceiptSHA) || !KILSN11finite(e.Risk) || e.Risk < 0 {
			return invalid("invalid risk receipt binding or value")
		}
		r.Evidence.RiskPresent, r.Evidence.RiskBinding, r.Evidence.RiskEvaluatorSHA, r.Evidence.Risk = true, e.RiskBinding, e.RiskEvaluatorSHA, e.Risk
		addFailure(e.Risk <= p.MaxRisk, "risk exceeds cap")
	}
	if e.StabilityPresent {
		if !e.OOSPresent || e.StabilityProtocolSHA != p.StabilityProtocolSHA || !bound(e.StabilityBinding, p.SealedOOSSHA, e.OOSBinding.ReceiptSHA) || !KILSN11finite(e.Stability) || e.Stability < 0 || e.Stability > 1 {
			return invalid("invalid stability receipt binding or value")
		}
		r.Evidence.StabilityPresent, r.Evidence.StabilityBinding, r.Evidence.StabilityProtocolSHA, r.Evidence.Stability = true, e.StabilityBinding, e.StabilityProtocolSHA, e.Stability
		addFailure(e.Stability >= p.MinStability, "stability below floor")
	}
	// Partial evidence and known failures survive UNKNOWN/BUDGET_EXHAUSTED;
	// absent or unbound payloads have not been copied into the receipt.
	if !r.TrialsKnown || e.TrialsSpent < p.TrialBudget {
		return stop(KILSN11Unknown, "incomplete trial spend or evidence")
	}
	if e.TrialsComplete < p.TrialBudget {
		return stop(KILSN11BudgetExhausted, "budget spent but incomplete trial evidence")
	}
	if !r.NullCountKnown || e.NullComplete < p.NullBudget || !e.NullValid {
		return stop(KILSN11Unknown, "missing or incomplete valid null calibration")
	}
	if !e.OOSPresent || !e.OOSIndependent || !e.OOSMatched {
		return stop(KILSN11Unknown, "missing independent matched OOS")
	}
	if !e.CostPresent || !e.RiskPresent || !e.StabilityPresent {
		return stop(KILSN11Unknown, "missing cost/risk/stability")
	}
	r.CompleteEvidence = true
	// Inclusive preregistered boundaries; only complete evidence can yield
	// an evaluative conclusion, and only further research may be considered.
	if len(r.Failures) > 0 {
		return stop(KILSN11NoAdvantage, "preregistered comparative evidence gates not met")
	}
	return stop(KILSN11FurtherResearch, "all declared synthetic evidence gates met; further research only")
}
