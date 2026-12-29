package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math"
	"time"
)

// C168 is a synthetic four-arm comparison adapter, NOT an implementation of
// Choruko, RSI or trend rules. It consumes already evaluated hypothetical
// fixed-notional outcomes. It does not fit, choose strategies or trade.
// An external source/data/right/PIT/OOS verification is still required.
const C168Mode = "SYNTHETIC_DEVELOPMENT_C168"
const C168Unit = "BP_FIXED_SYNTHETIC_NOTIONAL"
const C168MaxSlots = 8192

func C168ArmIDs() [4]string {
	return [4]string{"CHORUKO_HYPOTHESIS", "BTC_HOLD", "RSI_REVERSAL", "TREND"}
}

type C168Plan struct {
	Scope, Unit, DatasetVersion, SplitID string
	Manifest                             KRAEX07Manifest
	CommonBudget                         ArmMetadata // InitialCapital and FixedNotional in common currency; RiskBudget in fixed-notional bp.
	Versions                             [4]string   // caller-declared frozen arm versions, not verified strategy recipes
	StepMillis                           int64
	Cutoff                               time.Time // frozen as-of receipt cutoff for the complete development window
	PlanSHA                              string
}

type C168Slot struct {
	End, AvailableAt                                                           time.Time
	Status, Direction                                                          string // FILLED, FAILED, FLAT, NO_FILL, UNKNOWN
	GrossKnown, CostKnown, RiskKnown                                           bool
	GrossBP, FeeBP, SpreadBP, SlippageBP, FundingBP, FailureCostBP, RiskUsedBP int64
}

type C168ArmEvidence struct {
	ArmID, Version, PlanSHA string
	Budget                  ArmMetadata
	Slots                   []C168Slot
}

type C168ArmReport struct {
	ArmID, Version, ReceiptStatus                                                string
	Expected, Observed, Missing, Late, RiskKnown, NetKnown, Failed, Flat, NoFill int
	MetricsKnown                                                                 bool
	NetBP, ClosedStepDrawdownBP, WorstNetBP, TailSumBP                           int64
	TailCount                                                                    int // ceil(N/10); TailSumBP/TailCount is the descriptive worst-decile mean
}

type C168Contrast struct {
	Reference                                     string
	Known                                         bool
	NetDeltaBP, DrawdownDeltaBP, WorstSlotDeltaBP int64 // candidate minus baseline
}

type C168Report struct {
	Status, ActualEvidence, PlanSHA  string
	Gate                             KRAEX07Result
	Arms                             []C168ArmReport
	Contrasts                        []C168Contrast
	ActualVerified, TradingPermitted bool
}

func c168SHA(v any) string {
	raw, err := json.Marshal(v)
	if err != nil {
		return ""
	}
	h := sha256.Sum256(raw)
	return hex.EncodeToString(h[:])
}

// C168PlanDigest binds every declared plan field, including the common budget,
// partition/version identifiers, ordered arm versions and cutoff. It is a
// commitment to declared inputs, not a timestamp or independent attestation.
func C168PlanDigest(p C168Plan) string {
	p.PlanSHA = ""
	return c168SHA(struct {
		Domain string
		Plan   C168Plan
	}{"C168/plan/v1", p})
}

func C168EvidenceDigest(e C168ArmEvidence) string {
	return c168SHA(struct {
		Domain   string
		Evidence C168ArmEvidence
	}{"C168/path/v1", e})
}

func c168Time(t time.Time) bool {
	return !t.IsZero() && t.Location() == time.UTC && t.UnixMilli() > 0 &&
		t.UnixMilli() <= 253402300799999 && t.Equal(time.UnixMilli(t.UnixMilli()).UTC())
}

func c168Budget(a ArmMetadata) bool {
	for _, n := range []float64{a.InitialCapital, a.FixedNotional, a.RiskBudget, a.Leverage} {
		if math.IsNaN(n) || math.IsInf(n, 0) || n <= 0 || n > float64(C294MaxBP) {
			return false
		}
	}
	return c294ID(a.World) && c294ID(a.Cohort) && c294ID(a.Currency) && c294ID(a.MarginMode) &&
		a.RiskBudget == math.Trunc(a.RiskBudget)
}

func c168SlotStep(x C168Slot, budget int64) (C294Step, bool) {
	bad := C294Step{}
	if !c294Signed(x.GrossBP) || !c294Cost(x.FeeBP) || !c294Cost(x.SpreadBP) ||
		!c294Cost(x.SlippageBP) || !c294Signed(x.FundingBP) || !c294Cost(x.FailureCostBP) ||
		!c294Cost(x.RiskUsedBP) || x.RiskUsedBP > budget ||
		!x.GrossKnown && x.GrossBP != 0 || !x.CostKnown && (x.FeeBP != 0 || x.SpreadBP != 0 || x.SlippageBP != 0 || x.FundingBP != 0 || x.FailureCostBP != 0) ||
		!x.RiskKnown && x.RiskUsedBP != 0 {
		return bad, false
	}
	switch x.Status {
	case "UNKNOWN":
		if x.GrossKnown || x.CostKnown || x.RiskKnown || x.Direction != "" {
			return bad, false
		}
	case "FLAT", "NO_FILL":
		// Here flat/unfilled means explicitly no exposure and zero economics
		// over the entire slot. Missing flags still make the slot UNKNOWN.
		if x.Direction != "" || x.GrossBP != 0 || x.FeeBP != 0 || x.SpreadBP != 0 || x.SlippageBP != 0 || x.FundingBP != 0 || x.FailureCostBP != 0 || x.RiskUsedBP != 0 {
			return bad, false
		}
	case "FILLED", "FAILED":
		if x.Direction != "LONG" && x.Direction != "SHORT" || x.Status == "FILLED" && x.FailureCostBP != 0 {
			return bad, false
		}
	default:
		return bad, false
	}
	// Reuse C294's already accepted signed fixed-notional arithmetic and
	// closed-step path summary. This is not mark-to-market drawdown.
	s := c294StepFrom(C294TrainingRow{
		At: x.End.UnixMilli(), Status: x.Status, Direction: x.Direction,
		GrossKnown: x.GrossKnown, CostKnown: x.CostKnown,
		GrossBP: x.GrossBP, FeeBP: x.FeeBP, SpreadBP: x.SpreadBP,
		SlippageBP: x.SlippageBP, FundingBP: x.FundingBP, FailureCostBP: x.FailureCostBP,
	})
	return s, true
}

// C168Compare validates a 4-arm single common synthetic path, using existing
// KRAEX07 for a complete frozen receipt matrix, ParityCheck for common budget,
// and c294StepFrom/c294Summarize for signed fixed-notional path evidence.
// There is no complete-case comparison: all four paths and risk/cost flags
// must be known, independently of how many trades occurred.
func C168Compare(p C168Plan, receipts []KRAEX07ArmReceipt, paths []C168ArmEvidence) (C168Report, error) {
	hold := "HOLD_UNVERIFIED_CHORUKO_RULES_REAL_E0_RIGHTS_AND_OOS"
	invalid := func() (C168Report, error) {
		return C168Report{Status: "INVALID", ActualEvidence: hold}, errors.New("invalid C168 declared synthetic comparison")
	}
	m := p.Manifest
	ids := C168ArmIDs()
	if p.Scope != C168Mode || p.Unit != C168Unit || !c294ID(p.DatasetVersion) || !c294ID(p.SplitID) ||
		len(m.Arms) != 4 || len(m.Seeds) != 1 || len(m.FixtureIDs) != 1 || len(receipts) > 4 || len(paths) > 4 ||
		!c168Time(m.WindowStartUTC) || !c168Time(m.WindowEndUTC) || !c168Time(m.AvailableAtUTC) || !c168Time(p.Cutoff) ||
		!m.AvailableAtUTC.Before(m.WindowStartUTC) || p.Cutoff.Before(m.WindowEndUTC) ||
		p.StepMillis <= 0 || !c168Budget(p.CommonBudget) || p.CommonBudget.World != m.WorldID ||
		p.CommonBudget.Cohort != p.SplitID || len(p.PlanSHA) != 64 {
		return invalid()
	}
	for _, v := range []string{m.ExperimentID, m.CompletenessEvidenceID, m.WorldID, m.WorldManifestSHA256, m.DataSnapshotID, m.CostModelID, m.EvaluationSchemaID, m.Source, m.FixtureIDs[0]} {
		if !c294ID(v) {
			return invalid()
		}
	}
	span := m.WindowEndUTC.UnixMilli() - m.WindowStartUTC.UnixMilli()
	if span <= 0 || span%p.StepMillis != 0 || span/p.StepMillis > C168MaxSlots {
		return invalid()
	}
	n := int(span / p.StepMillis)
	index := map[string]int{}
	for i, id := range ids {
		if !c294ID(p.Versions[i]) {
			return invalid()
		}
		index[id] = i
	}
	for _, a := range m.Arms {
		i, ok := index[a.ArmID]
		if !ok || i == 0 && a.Role != KRAEX07RoleCandidate || i != 0 && a.Role != KRAEX07RoleBaseline {
			return invalid()
		}
	}
	if p.PlanSHA != C168PlanDigest(p) {
		return invalid()
	}
	// Validate all bounded identities but never admit a late receipt into the
	// gate or inspect its outcome payload. A late complete receipt is absent.
	visible := make([]KRAEX07ArmReceipt, 0, len(receipts))
	byR := map[string]KRAEX07ArmReceipt{}
	seen := map[string]bool{}
	for _, r := range receipts {
		if _, ok := index[r.ArmID]; !ok || seen[r.ArmID] || !c168Time(r.AvailableAtUTC) {
			return invalid()
		}
		seen[r.ArmID] = true
		if r.AvailableAtUTC.After(p.Cutoff) {
			continue
		}
		if r.AvailableAtUTC.Before(m.AvailableAtUTC) ||
			r.Status == KRAEX07OutcomeComplete && r.AvailableAtUTC.Before(m.WindowEndUTC) ||
			!r.ObservedThroughUTC.IsZero() && (!c168Time(r.ObservedThroughUTC) || r.AvailableAtUTC.Before(r.ObservedThroughUTC)) {
			return invalid()
		}
		byR[r.ArmID] = r
		visible = append(visible, r)
	}
	gate := KRAEX07EvaluateGate(m, visible, KRAEX07DefaultLimits())
	if gate.Status == KRAEX07StatusInvalid {
		return invalid()
	}
	byP := map[string]C168ArmEvidence{}
	for _, e := range paths {
		i, ok := index[e.ArmID]
		if _, dup := byP[e.ArmID]; !ok || dup || len(e.Slots) > n {
			return invalid()
		}
		byP[e.ArmID] = e
		// A visible receipt is needed before its path can be considered known.
		if r, yes := byR[e.ArmID]; yes {
			for _, x := range e.Slots {
				if len(x.Status) > 8 || len(x.Direction) > 5 {
					return invalid()
				}
			}
			if e.Version != p.Versions[i] || e.PlanSHA != p.PlanSHA || !c168Budget(e.Budget) ||
				ParityCheck(e.Budget, p.CommonBudget) != nil || r.OutcomeDigest == "" ||
				r.OutcomeDigest != C168EvidenceDigest(e) {
				return invalid()
			}
		}
	}

	out := C168Report{Status: "UNKNOWN_INCOMPLETE_SYNTHETIC_EVIDENCE", ActualEvidence: hold, PlanSHA: p.PlanSHA, Gate: gate}
	all := gate.Status == KRAEX07StatusComparable
	for i, id := range ids {
		a := C168ArmReport{ArmID: id, Version: p.Versions[i], Expected: n, Missing: n, ReceiptStatus: "ABSENT"}
		r, exists := byR[id]
		e, hasPath := byP[id]
		if exists {
			a.ReceiptStatus = string(r.Status)
		}
		if exists && hasPath {
			rows := map[int64]C168Slot{}
			end0 := m.WindowStartUTC.UnixMilli()
			prev := end0
			for _, x := range e.Slots {
				if !c168Time(x.End) || !c168Time(x.AvailableAt) || x.AvailableAt.Before(x.End) ||
					x.End.After(m.WindowEndUTC) || x.End.UnixMilli() <= prev ||
					(x.End.UnixMilli()-end0)%p.StepMillis != 0 {
					return invalid()
				}
				prev = x.End.UnixMilli()
				if x.AvailableAt.After(r.AvailableAtUTC) || x.AvailableAt.After(p.Cutoff) {
					a.Late++
					continue
				}
				// A partial FAILED/MISSING receipt can attest observations only
				// through its declared boundary. Zero means no observed slots.
				// A matching payload digest does not enlarge that boundary.
				if r.ObservedThroughUTC.IsZero() || x.End.After(r.ObservedThroughUTC) {
					return invalid()
				}
				rows[x.End.UnixMilli()] = x
			}
			steps := make([]C294Step, 0, n)
			for j := 1; j <= n; j++ {
				at := end0 + int64(j)*p.StepMillis
				x, ok := rows[at]
				if !ok {
					steps = append(steps, C294Step{TrainAt: at, Status: "UNKNOWN"})
					continue
				}
				step, ok := c168SlotStep(x, int64(p.CommonBudget.RiskBudget))
				if !ok {
					return invalid()
				}
				a.Observed++
				if x.RiskKnown {
					a.RiskKnown++
				}
				steps = append(steps, step)
			}
			a.Missing = n - a.Observed
			q := c294Summarize(steps, n, C294MaxBP, end0)
			a.NetKnown = q.NetKnown
			a.Failed = q.Failed
			a.Flat = q.Flat
			a.NoFill = q.NoFill
			a.MetricsKnown = r.Status == KRAEX07OutcomeComplete && q.FullKnown && a.RiskKnown == n
			if a.MetricsKnown {
				a.NetBP, a.ClosedStepDrawdownBP, a.WorstNetBP = q.FullNetBP, q.ClosedStepDrawdownBP, q.WorstNetBP
				a.TailCount, a.TailSumBP = q.TailCount, q.TailSumBP
			}
		}
		if !a.MetricsKnown {
			all = false
		}
		out.Arms = append(out.Arms, a)
	}
	for i := 1; i < len(ids); i++ {
		a, b := out.Arms[0], out.Arms[i]
		c := C168Contrast{Reference: b.ArmID, Known: all}
		if all {
			c.NetDeltaBP = a.NetBP - b.NetBP
			c.DrawdownDeltaBP = a.ClosedStepDrawdownBP - b.ClosedStepDrawdownBP
			c.WorstSlotDeltaBP = a.WorstNetBP - b.WorstNetBP
		}
		out.Contrasts = append(out.Contrasts, c)
	}
	if all {
		out.Status = "SYNTHETIC_PAIRED_DIAGNOSTIC_ONLY"
	}
	return out, nil
}
