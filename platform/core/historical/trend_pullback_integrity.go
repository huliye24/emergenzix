package historical

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math"
	"sort"
	"time"
)

// TrendPullbackState is a synthetic research description, not an executable
// hold/exit signal, risk exemption, or proof of causal/market validity.
type TrendPullbackState string

const (
	TrendContinuation        TrendPullbackState = "CONTINUATION"
	TrendOrdinaryPullback    TrendPullbackState = "ORDINARY_PULLBACK"
	TrendStress              TrendPullbackState = "STRESS"
	TrendDriverDeterioration TrendPullbackState = "DRIVER_DETERIORATION"
	TrendThesisInvalidated   TrendPullbackState = "THESIS_INVALIDATED"
	TrendPullbackUnknown     TrendPullbackState = "UNKNOWN"
)

type TrendPullbackRole string

const (
	TrendPullbackThesis        TrendPullbackRole = "THESIS"
	TrendPullbackPrice         TrendPullbackRole = "PRICE_STRUCTURE"
	TrendPullbackParticipation TrendPullbackRole = "DIRECTIONAL_PARTICIPATION"
	TrendPullbackLiquidity     TrendPullbackRole = "MARKET_LIQUIDITY"
	TrendPullbackTime          TrendPullbackRole = "TIME_STRUCTURE"
	TrendPullbackMarginRisk    TrendPullbackRole = "MARGIN_LIQUIDATION_CONSTRAINT"
	TrendPullbackLiquidityRisk TrendPullbackRole = "EXECUTION_LIQUIDITY_CONSTRAINT"
	TrendPullbackAccountRisk   TrendPullbackRole = "ACCOUNT_RISK_CONSTRAINT"
)
const (
	TrendPullbackPriceContinuation = "CONTINUATION"
	TrendPullbackPriceWithin       = "PULLBACK_WITHIN_TOLERANCE"
	TrendPullbackPriceOutside      = "PULLBACK_OUTSIDE_TOLERANCE"
	TrendPullbackPricePressure     = "STRUCTURAL_PRESSURE"
	TrendPullbackSupport           = "SUPPORTS"
	TrendPullbackPressure          = "PRESSURE"
	TrendPullbackClear             = "CLEAR"
	TrendPullbackBreach            = "BREACH"
	TrendPullbackUnknownValue      = "UNKNOWN"
)

type TrendPullbackRequirement struct {
	ID   string
	Role TrendPullbackRole
	// AssessmentSpecSHA256 binds the caller's preregistered categorical
	// assessment, including its horizon/rules. MaxAge is explicit caller policy.
	AssessmentSpecSHA256 string
	MaxAge               time.Duration
}
type TrendPullbackPlan struct {
	PreregistrationID, EvidenceClass, WorldSHA256 string
	PreregisteredAt                               time.Time // asserted synthetic logical clock, not authentication
	Proposition                                   TrendProposition
	Requirements                                  []TrendPullbackRequirement
}
type TrendPullbackDriverReceipt struct {
	PlanSHA256, AssessmentSpecSHA256, SourceSHA256 string
	Observation                                    TrendEvidenceObservation // existing T324.1 scope, evidence and clocks
}

// Caller-supplied categorical evidence. Values do not constitute a new
// indicator or estimated probability. SourceSHA256 is a claimed provenance
// reference, not authenticated source or unique receipt identity.
type TrendPullbackReceipt struct {
	PlanSHA256, ID, AssessmentSpecSHA256, SourceSHA256 string
	Role                                               TrendPullbackRole
	EventAt, ObservedAt, AvailableAt, ValidUntil       time.Time
	Value                                              string
	HasAdverseExcursion                                bool
	// Optional only for UNKNOWN price assessments, otherwise required price
	// diagnostic. Nonnegative finite fraction; never used as a threshold.
	AdverseExcursionFraction float64
}
type TrendPullbackEvidenceView struct {
	ID                       string
	Role                     TrendPullbackRole
	Value, Reason            string
	SourceSHA256             string
	HasAdverseExcursion      bool
	AdverseExcursionFraction float64
	// Only admitted as-of rows expose clocks; invisible or malformed rows
	// remain unknown without leaking their payload.
	EventAt, ObservedAt, AvailableAt, ValidUntil time.Time
}
type TrendPullbackCoverage struct {
	Expected, Known, Missing, Unknown int
	Fraction                          float64
}
type TrendPullbackReport struct {
	PlanSHA256   string
	State        TrendPullbackState
	StateReason  string
	ThesisStatus TrendHypothesisStatus
	// Existing T324.1 snapshot with only admissible observations; never
	// substitute a proxy or price assessment for a registered causal falsifier.
	Thesis                                        TrendPropositionSnapshot
	ThesisEvidence, ContextEvidence, RiskEvidence []TrendPullbackEvidenceView
	ThesisCoverage, ContextCoverage, RiskCoverage TrendPullbackCoverage
	CounterevidenceIDs, TriggeredFalsifierIDs     []string
	ConflictDrivers, ConflictContextRoles         []string
	PriceTolerance                                string // WITHIN, OUTSIDE, NOT_APPLICABLE, UNKNOWN
	// Independent caller-assessed capital survival constraints; never used
	// to authorize a trade or overwrite the descriptive trend state.
	SurvivalStatus                                string // CLEAR, BREACH, UNKNOWN
	SurvivalReasons                               []string
	RejectedThesis, RejectedContext, RejectedRisk int
}

func pullbackContextRole(r TrendPullbackRole) bool {
	return r == TrendPullbackPrice || r == TrendPullbackParticipation || r == TrendPullbackLiquidity || r == TrendPullbackTime
}
func pullbackRiskRole(r TrendPullbackRole) bool {
	return r == TrendPullbackMarginRisk || r == TrendPullbackLiquidityRisk || r == TrendPullbackAccountRisk
}
func pullbackID(s string) bool     { return materialID(s) }
func pullbackDigest(s string) bool { return materialDigest(s) }
func pullbackCanonical(p TrendPullbackPlan) (TrendPullbackPlan, error) {
	fail := func() (TrendPullbackPlan, error) {
		return TrendPullbackPlan{}, errors.New("invalid preregistered synthetic pullback plan")
	}
	if p.EvidenceClass != "SYNTHETIC" || !pullbackID(p.PreregistrationID) || !pullbackDigest(p.WorldSHA256) || !trendContractUTC(p.PreregisteredAt) || p.PreregisteredAt.After(p.Proposition.DecisionAt) || len(p.Requirements) == 0 || len(p.Requirements) > trendMaxReferences+256 {
		return fail()
	}
	empty, e := EvaluateTrendProposition(p.Proposition, nil)
	if e != nil {
		return fail()
	}
	p.Proposition = empty.Proposition
	thesis := map[string]TrendEvidenceKind{}
	for _, d := range p.Proposition.Drivers {
		for _, r := range d.Evidence {
			thesis[r.ID] = r.Kind
		}
	}
	// Existing T324.1 permits broader falsifiers. This narrower persistence
	// audit requires registered causal-driver evidence, never price/proxy/noise
	// alone, to invalidate a thesis. Do not rewrite or reinterpret that contract.
	for _, c := range p.Proposition.Invalidations {
		if thesis[c.EvidenceID] != TrendDriverEvidence {
			return fail()
		}
	}
	p.Requirements = append([]TrendPullbackRequirement(nil), p.Requirements...)
	sort.Slice(p.Requirements, func(i, j int) bool { return p.Requirements[i].ID < p.Requirements[j].ID })
	roles := map[TrendPullbackRole]int{}
	for i, r := range p.Requirements {
		if !pullbackID(r.ID) || !pullbackDigest(r.AssessmentSpecSHA256) || r.MaxAge <= 0 || i > 0 && r.ID == p.Requirements[i-1].ID {
			return fail()
		}
		_, isThesis := thesis[r.ID]
		if (r.Role == TrendPullbackThesis) != isThesis || r.Role != TrendPullbackThesis && !pullbackContextRole(r.Role) && !pullbackRiskRole(r.Role) {
			return fail()
		}
		roles[r.Role]++
	}
	if roles[TrendPullbackThesis] != len(thesis) {
		return fail()
	}
	for _, r := range []TrendPullbackRole{TrendPullbackPrice, TrendPullbackParticipation, TrendPullbackLiquidity, TrendPullbackTime, TrendPullbackMarginRisk, TrendPullbackLiquidityRisk, TrendPullbackAccountRisk} {
		if roles[r] == 0 {
			return fail()
		}
	}
	return p, nil
}
func pullbackPlanDigest(p TrendPullbackPlan) string {
	b, _ := json.Marshal(p)
	h := sha256.Sum256(append([]byte("T324.3/pullback-synthetic.v1\x00"), b...))
	return hex.EncodeToString(h[:])
}
func (p TrendPullbackPlan) Digest() (string, error) {
	q, e := pullbackCanonical(p)
	if e != nil {
		return "", e
	}
	return pullbackPlanDigest(q), nil
}

// A valid future availability is excluded before inspecting identity/content.
// Malformed UTC is not a source of an implicit future exemption.
func pullbackFuture(a, decision time.Time) bool { return trendContractUTC(a) && a.After(decision) }
func pullbackClock(event, observed, available, until, decision time.Time, maxAge time.Duration) string {
	if !trendContractUTC(event) || !trendContractUTC(observed) || !trendContractUTC(available) || !trendContractUTC(until) || observed.Before(event) || available.Before(observed) || !until.After(available) || available.After(decision) {
		return "invalid_clock"
	}
	// Sub saturates at time.Duration limits; compare by checked endpoint rather
	// than allowing extremely old times to equal a maximum-duration policy.
	age := decision.Sub(event)
	if age < 0 || !event.Add(age).Equal(decision) || age > maxAge || !decision.Before(until) {
		return "stale"
	}
	return ""
}
func pullbackView(r TrendPullbackRequirement) TrendPullbackEvidenceView {
	return TrendPullbackEvidenceView{ID: r.ID, Role: r.Role, Value: TrendPullbackUnknownValue, Reason: "missing"}
}
func pullbackKnown(v TrendPullbackEvidenceView) bool {
	return v.Reason == "as_of" && v.Value != TrendPullbackUnknownValue
}
func pullbackCount(c *TrendPullbackCoverage, vs []TrendPullbackEvidenceView) {
	for _, v := range vs {
		c.Expected++
		if pullbackKnown(v) {
			c.Known++
		} else if v.Reason == "missing" {
			c.Missing++
		} else {
			c.Unknown++
		}
	}
	if c.Expected > 0 {
		c.Fraction = float64(c.Known) / float64(c.Expected)
	}
}
func pullbackReceiptView(r TrendPullbackRequirement, o TrendPullbackReceipt, decision time.Time, planHash string) TrendPullbackEvidenceView {
	v := pullbackView(r)
	v.Reason = "binding"
	if o.PlanSHA256 != planHash || o.Role != r.Role || o.AssessmentSpecSHA256 != r.AssessmentSpecSHA256 || !pullbackDigest(o.SourceSHA256) {
		return v
	}
	if reason := pullbackClock(o.EventAt, o.ObservedAt, o.AvailableAt, o.ValidUntil, decision, r.MaxAge); reason != "" {
		v.Reason = reason
		return v
	}
	v.Reason = "invalid_assessment"
	finite := !math.IsInf(o.AdverseExcursionFraction, 0) && !math.IsNaN(o.AdverseExcursionFraction)
	if !finite || o.AdverseExcursionFraction < 0 || !o.HasAdverseExcursion && o.AdverseExcursionFraction != 0 {
		return v
	}
	if r.Role == TrendPullbackPrice {
		switch o.Value {
		case TrendPullbackPriceContinuation, TrendPullbackPriceWithin, TrendPullbackPriceOutside, TrendPullbackPricePressure:
			if !o.HasAdverseExcursion {
				return v
			}
		case TrendPullbackUnknownValue:
		default:
			return v
		}
	} else {
		if o.HasAdverseExcursion {
			return v
		}
		if pullbackContextRole(r.Role) && o.Value != TrendPullbackSupport && o.Value != TrendPullbackPressure && o.Value != TrendPullbackUnknownValue {
			return v
		}
		if pullbackRiskRole(r.Role) && o.Value != TrendPullbackClear && o.Value != TrendPullbackBreach && o.Value != TrendPullbackUnknownValue {
			return v
		}
	}
	v.Value = o.Value
	v.SourceSHA256 = o.SourceSHA256
	v.EventAt, v.ObservedAt, v.AvailableAt, v.ValidUntil = o.EventAt, o.ObservedAt, o.AvailableAt, o.ValidUntil
	v.HasAdverseExcursion = o.HasAdverseExcursion
	v.AdverseExcursionFraction = o.AdverseExcursionFraction
	v.Reason = "as_of"
	if o.Value == TrendPullbackUnknownValue {
		v.Reason = "explicit_unknown"
	}
	return v
}

// EvaluateTrendPullbackIntegrity reuses the accepted T324.1 evaluator;
// categorical context/risk receipts require their own bound PIT policies.
// No threshold fitting, price-derived falsification, or risk engine is here.
func EvaluateTrendPullbackIntegrity(plan TrendPullbackPlan, drivers []TrendPullbackDriverReceipt, contextAndRisk []TrendPullbackReceipt) (TrendPullbackReport, error) {
	p, e := pullbackCanonical(plan)
	if e != nil {
		return TrendPullbackReport{}, e
	}
	if len(drivers) > trendMaxObservations || len(contextAndRisk) > 8192 {
		return TrendPullbackReport{}, errors.New("oversized evidence envelope")
	}
	out := TrendPullbackReport{PlanSHA256: pullbackPlanDigest(p), State: TrendPullbackUnknown, StateReason: "incomplete_or_conflicting_evidence", ThesisStatus: TrendHypothesisUnknown, PriceTolerance: "UNKNOWN", SurvivalStatus: "UNKNOWN"}
	d := p.Proposition.DecisionAt
	req := map[string]TrendPullbackRequirement{}
	for _, r := range p.Requirements {
		req[r.ID] = r
	}
	driverRows := map[string]TrendPullbackDriverReceipt{}
	driverCount := map[string]int{}
	for _, a := range drivers {
		o := a.Observation
		if pullbackFuture(o.AvailableAt, d) {
			continue
		}
		r, ok := req[o.ID]
		if !ok || r.Role != TrendPullbackThesis {
			out.RejectedThesis++
			continue
		}
		driverCount[o.ID]++
		if driverCount[o.ID] == 1 {
			driverRows[o.ID] = a
		}
	}
	ctxRows := map[string]TrendPullbackReceipt{}
	ctxCount := map[string]int{}
	for _, o := range contextAndRisk {
		if pullbackFuture(o.AvailableAt, d) {
			continue
		}
		r, ok := req[o.ID]
		if !ok || r.Role == TrendPullbackThesis {
			// Unexpected claims cannot promote either panel. Unknown category is
			// conservatively both; named risk claims only affect survival integrity.
			if pullbackRiskRole(o.Role) {
				out.RejectedRisk++
			} else if pullbackContextRole(o.Role) {
				out.RejectedContext++
			} else {
				out.RejectedRisk++
				out.RejectedContext++
			}
			continue
		}
		ctxCount[o.ID]++
		if ctxCount[o.ID] == 1 {
			ctxRows[o.ID] = o
		}
	}
	pre := map[string]TrendPullbackEvidenceView{}
	admissible := []TrendEvidenceObservation{}
	for _, r := range p.Requirements {
		if r.Role != TrendPullbackThesis {
			continue
		}
		v := pullbackView(r)
		if driverCount[r.ID] > 1 {
			v.Reason = "duplicate_visible"
		} else if a, ok := driverRows[r.ID]; ok {
			o := a.Observation
			if a.PlanSHA256 != out.PlanSHA256 || a.AssessmentSpecSHA256 != r.AssessmentSpecSHA256 || !pullbackDigest(a.SourceSHA256) {
				v.Reason = "binding"
			} else if reason := pullbackClock(o.EventAt, o.ObservedAt, o.AvailableAt, o.ValidUntil, d, r.MaxAge); reason != "" {
				v.Reason = reason
			} else {
				admissible = append(admissible, o)
				v.Reason = "candidate"
			}
		}
		pre[r.ID] = v
	}
	snap, e := EvaluateTrendProposition(p.Proposition, admissible)
	if e != nil {
		return TrendPullbackReport{}, e
	}
	out.Thesis = snap
	out.ThesisStatus = snap.Status
	causalOpposed := false
	driverConflict := false
	for _, driver := range snap.Drivers {
		if driver.Status == TrendHypothesisConflict {
			driverConflict = true
			out.ConflictDrivers = append(out.ConflictDrivers, driver.ID)
		}
		for _, e := range driver.Evidence {
			v := pre[e.Requirement.ID]
			if v.Reason == "candidate" {
				v.Value = string(e.Status)
				v.Reason = e.Reason
				if e.Observation != nil {
					v.SourceSHA256 = driverRows[v.ID].SourceSHA256
					o := e.Observation
					v.EventAt, v.ObservedAt, v.AvailableAt, v.ValidUntil = o.EventAt, o.ObservedAt, o.AvailableAt, o.ValidUntil
				}
			}
			if pullbackKnown(v) && e.Status == TrendEvidenceOpposes {
				out.CounterevidenceIDs = append(out.CounterevidenceIDs, v.ID)
				if e.Requirement.Kind == TrendDriverEvidence {
					causalOpposed = true
				}
			}
			out.ThesisEvidence = append(out.ThesisEvidence, v)
		}
	}
	for _, f := range snap.Invalidations {
		if f.Status == TrendInvalidationTriggered {
			out.TriggeredFalsifierIDs = append(out.TriggeredFalsifierIDs, f.ID)
		}
	}
	contexts := map[TrendPullbackRole]map[string]bool{}
	riskBreach := false
	for _, r := range p.Requirements {
		if r.Role == TrendPullbackThesis {
			continue
		}
		v := pullbackView(r)
		if ctxCount[r.ID] > 1 {
			v.Reason = "duplicate_visible"
		} else if o, ok := ctxRows[r.ID]; ok {
			v = pullbackReceiptView(r, o, d, out.PlanSHA256)
		}
		if pullbackRiskRole(r.Role) {
			out.RiskEvidence = append(out.RiskEvidence, v)
			if pullbackKnown(v) && v.Value == TrendPullbackBreach {
				riskBreach = true
				out.SurvivalReasons = append(out.SurvivalReasons, v.ID+":BREACH")
			} else if !pullbackKnown(v) {
				out.SurvivalReasons = append(out.SurvivalReasons, v.ID+":"+v.Reason)
			}
		} else {
			out.ContextEvidence = append(out.ContextEvidence, v)
			if contexts[r.Role] == nil {
				contexts[r.Role] = map[string]bool{}
			}
			if pullbackKnown(v) {
				contexts[r.Role][v.Value] = true
				if v.Value == TrendPullbackPressure || v.Value == TrendPullbackPriceOutside || v.Value == TrendPullbackPricePressure {
					out.CounterevidenceIDs = append(out.CounterevidenceIDs, v.ID)
				}
			} else {
				contexts[r.Role][TrendPullbackUnknownValue] = true
			}
		}
	}
	sort.Strings(out.CounterevidenceIDs)
	for _, r := range []TrendPullbackRole{TrendPullbackPrice, TrendPullbackParticipation, TrendPullbackLiquidity, TrendPullbackTime} {
		n := 0
		for value := range contexts[r] {
			if value != TrendPullbackUnknownValue {
				n++
			}
		}
		if n > 1 {
			out.ConflictContextRoles = append(out.ConflictContextRoles, string(r))
		}
	}
	pullbackCount(&out.ThesisCoverage, out.ThesisEvidence)
	pullbackCount(&out.ContextCoverage, out.ContextEvidence)
	pullbackCount(&out.RiskCoverage, out.RiskEvidence)
	if out.RejectedRisk > 0 {
		out.SurvivalReasons = append(out.SurvivalReasons, "unregistered_risk_receipt")
	}
	if riskBreach {
		out.SurvivalStatus = TrendPullbackBreach
	} else if out.RejectedRisk == 0 && out.RiskCoverage.Known == out.RiskCoverage.Expected {
		out.SurvivalStatus = TrendPullbackClear
	}
	price := contexts[TrendPullbackPrice]
	if len(price) == 1 {
		switch {
		case price[TrendPullbackPriceContinuation]:
			out.PriceTolerance = "NOT_APPLICABLE"
		case price[TrendPullbackPriceWithin]:
			out.PriceTolerance = "WITHIN"
		case price[TrendPullbackPriceOutside]:
			out.PriceTolerance = "OUTSIDE"
		}
	}
	if out.RejectedThesis > 0 {
		out.ThesisStatus = TrendHypothesisUnknown
	}
	// A valid registered causal falsifier is conclusive negative evidence even
	// if ancillary context is absent; coverage and independent risk remain
	// unknown there. No contextual value or percentage can trigger this state.
	if out.ThesisStatus == TrendHypothesisInvalidated {
		out.State = TrendThesisInvalidated
		out.StateReason = "registered_causal_falsifier"
		return out, nil
	}
	if out.RejectedThesis > 0 || out.RejectedContext > 0 || out.ThesisCoverage.Known != out.ThesisCoverage.Expected || out.ContextCoverage.Known != out.ContextCoverage.Expected || driverConflict {
		return out, nil
	}
	if causalOpposed {
		out.State = TrendDriverDeterioration
		out.StateReason = "causal_opposition_without_triggered_falsifier"
		return out, nil
	}
	if out.ThesisStatus != TrendHypothesisSupported {
		return out, nil
	}
	pressure := len(out.ConflictContextRoles) > 0 || price[TrendPullbackPriceOutside] || price[TrendPullbackPricePressure]
	for _, r := range []TrendPullbackRole{TrendPullbackParticipation, TrendPullbackLiquidity, TrendPullbackTime} {
		pressure = pressure || contexts[r][TrendPullbackPressure]
	}
	switch {
	case pressure:
		out.State = TrendStress
		out.StateReason = "context_pressure_or_disagreement"
	case price[TrendPullbackPriceWithin]:
		out.State = TrendOrdinaryPullback
		out.StateReason = "thesis_supported_and_frozen_pullback_tolerance_within"
	case price[TrendPullbackPriceContinuation]:
		out.State = TrendContinuation
		out.StateReason = "thesis_supported_and_context_supportive"
	}
	return out, nil
}
