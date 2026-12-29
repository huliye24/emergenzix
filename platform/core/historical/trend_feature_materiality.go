package historical

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"slices"
	"sort"
)

// This audit compares supplied, frozen decision-layer receipts. It neither
// computes a prediction nor selects features, fits thresholds, changes a
// policy or certifies that unchanged decisions mean zero information value.
type TrendMaterialityClass string

const (
	TrendMaterial               TrendMaterialityClass = "MATERIAL"
	TrendRedundant              TrendMaterialityClass = "REDUNDANT"
	TrendConditional            TrendMaterialityClass = "CONDITIONAL"
	TrendMaterialityUnknown     TrendMaterialityClass = "UNKNOWN"
	TrendMaterialityBaseline                          = "BASELINE"
	TrendMaterialityMaxFeatures                       = 128
	TrendMaterialityMaxGroups                         = 64
	TrendMaterialityMaxSamples                        = 4096
	TrendMaterialityMaxReceipts                       = 65536
)

type TrendMaterialityFeature struct {
	ID string
	// Protected is caller-preregistered tail-risk relevance, NOT an inferred risk score.
	Protected bool
	// MaxAgeSeconds is caller-frozen event-to-decision freshness. No default
	// and no fitted threshold; zero or negative policy is invalid.
	MaxAgeSeconds int64
}
type TrendMaterialityGroup struct {
	ID      string
	Removed []string // exact preregistered singleton or grouped ablation
}
type TrendMaterialityInput struct {
	FeatureID, ContentSHA256                  string
	EventAtUTC, ObservedAtUTC, AvailableAtUTC int64
}
type TrendMaterialitySample struct {
	ID, Condition, WorldID, WorldSHA256, PropositionID, PropositionVersion string
	Instrument                                                             string
	Direction                                                              TrendDirection
	DecisionAtUTC                                                          int64
	// RareRisk is a frozen condition, not identified from the eventual outcome.
	RareRisk bool
	Inputs   []TrendMaterialityInput
}
type TrendMaterialityPlan struct {
	PreregistrationID, EvaluatorSHA256, FeatureVersion string
	// SYNTHETIC only: declaration and freeze are caller-asserted logical
	// experiment clocks, never authenticated historical/real preregistration.
	EvidenceClass                   string
	PreregisteredAtUTC, FrozenAtUTC int64
	Features                        []TrendMaterialityFeature
	Groups                          []TrendMaterialityGroup
	Samples                         []TrendMaterialitySample
}

// Receipt is a caller-supplied replay result, not a self-issued approval.
// Exact nonremoved input identities, evidence dates, world and common
// evaluator are bound to a preregistered sample. ReceiptSHA256 identifies
// the caller-claimed receipt record, not a locally authenticated digest
// of raw evidence. Only structurally bound claims can own a digest slot.
type TrendMaterialityReceipt struct {
	PlanSHA256, ReceiptSHA256, SampleID, ArmID, WorldSHA256, EvaluatorSHA256 string
	PropositionID, PropositionVersion                                        string
	DecisionAtUTC, AvailableAtUTC                                            int64 // when the replay result was available for review
	Inputs                                                                   []TrendMaterialityInput
	Status                                                                   string // COMPLETE, FAILED, UNKNOWN, INVALID
	Decision                                                                 string // HOLD, EXIT, OBSERVE
	Thesis                                                                   TrendHypothesisStatus
	Risk                                                                     string // CLEAR, BREACH, UNKNOWN
}
type TrendMaterialityCell struct {
	SampleID, Condition                         string
	RareRisk                                    bool
	Status, Reason                              string // COMPLETE / UNKNOWN / INVALID / FAILED / MISSING
	DecisionChanged, ThesisChanged, RiskChanged bool
}
type TrendMaterialityCounts struct {
	Expected, Matched, Changed, Unchanged, Missing, Failed, Invalid, Unknown int
	DecisionChanged, ThesisChanged, RiskChanged                              int
}
type TrendMaterialityStratum struct {
	Condition string
	RareRisk  bool
	Counts    TrendMaterialityCounts
}
type TrendMaterialityGroupReport struct {
	ID             string
	Removed        []string
	Protected      bool
	Class          TrendMaterialityClass
	Reason         string
	Counts         TrendMaterialityCounts
	RareRiskCounts TrendMaterialityCounts
	Strata         []TrendMaterialityStratum
	Cells          []TrendMaterialityCell
}
type TrendMaterialityReport struct {
	PlanSHA256, DesignSHA256 string
	RejectedVisibleReceipts  int
	Groups                   []TrendMaterialityGroupReport
	// REDUNDANT means unchanged on this complete frozen decision cohort only.
	// It is never permission to discard data or remove a feature, especially
	// a risk feature. No claim about prediction or economic information follows.
}

func materialID(s string) bool     { return jlm1471Identifier(s) }
func materialDigest(s string) bool { return jlm1471Digest(s, 64) }
func materialTime(t int64) bool    { return jlm1471UnixSecond(t) }

func materialInputs(in []TrendMaterialityInput) []TrendMaterialityInput {
	out := append([]TrendMaterialityInput(nil), in...)
	sort.Slice(out, func(i, j int) bool { return out[i].FeatureID < out[j].FeatureID })
	return out
}

// Canonicalization validates bounds before copying and never modifies input.
func materialCanonical(p TrendMaterialityPlan) (TrendMaterialityPlan, error) {
	bad := func() (TrendMaterialityPlan, error) {
		return TrendMaterialityPlan{}, errors.New("invalid frozen materiality plan")
	}
	if !materialID(p.PreregistrationID) || !materialDigest(p.EvaluatorSHA256) || !materialID(p.FeatureVersion) || !materialTime(p.FrozenAtUTC) || p.EvidenceClass != "SYNTHETIC" || !materialTime(p.PreregisteredAtUTC) || p.PreregisteredAtUTC > p.FrozenAtUTC ||
		len(p.Features) == 0 || len(p.Features) > TrendMaterialityMaxFeatures || len(p.Groups) == 0 || len(p.Groups) > TrendMaterialityMaxGroups || len(p.Samples) == 0 || len(p.Samples) > TrendMaterialityMaxSamples ||
		len(p.Samples)*(len(p.Groups)+1) > TrendMaterialityMaxReceipts {
		return bad()
	}
	out := p
	out.Features = append([]TrendMaterialityFeature(nil), p.Features...)
	sort.Slice(out.Features, func(i, j int) bool { return out.Features[i].ID < out.Features[j].ID })
	features := make(map[string]bool, len(out.Features))
	for i, f := range out.Features {
		if !materialID(f.ID) || f.MaxAgeSeconds <= 0 || i > 0 && f.ID == out.Features[i-1].ID {
			return bad()
		}
		features[f.ID] = f.Protected
	}
	out.Groups = append([]TrendMaterialityGroup(nil), p.Groups...)
	sort.Slice(out.Groups, func(i, j int) bool { return out.Groups[i].ID < out.Groups[j].ID })
	groupKeys := map[string]bool{}
	for i, g := range out.Groups {
		if !materialID(g.ID) || g.ID == TrendMaterialityBaseline || i > 0 && g.ID == out.Groups[i-1].ID || len(g.Removed) == 0 || len(g.Removed) > len(features) {
			return bad()
		}
		g.Removed = append([]string(nil), g.Removed...)
		sort.Strings(g.Removed)
		for j, id := range g.Removed {
			if _, ok := features[id]; !ok || j > 0 && id == g.Removed[j-1] {
				return bad()
			}
		}
		key, _ := json.Marshal(g.Removed)
		if groupKeys[string(key)] {
			return bad()
		}
		groupKeys[string(key)] = true
		out.Groups[i] = g
	}
	out.Samples = append([]TrendMaterialitySample(nil), p.Samples...)
	sort.Slice(out.Samples, func(i, j int) bool { return out.Samples[i].ID < out.Samples[j].ID })
	// A single world-decision opportunity is not multiple independent samples.
	type opportunity struct {
		world, instrument string
		at                int64
	}
	opportunities := map[opportunity]bool{}
	worldHashes, worldIDs := map[string]string{}, map[string]string{}
	for i, s := range out.Samples {
		if !materialID(s.ID) || !materialID(s.Condition) || !materialID(s.WorldID) || !materialDigest(s.WorldSHA256) || !materialID(s.PropositionID) || !materialID(s.PropositionVersion) || !materialID(s.Instrument) ||
			(s.Direction != TrendUp && s.Direction != TrendDown) || !materialTime(s.DecisionAtUTC) || s.DecisionAtUTC < p.PreregisteredAtUTC || i > 0 && s.ID == out.Samples[i-1].ID || len(s.Inputs) > len(features) {
			return bad()
		}
		if h, ok := worldHashes[s.WorldID]; ok && h != s.WorldSHA256 {
			return bad()
		}
		if id, ok := worldIDs[s.WorldSHA256]; ok && id != s.WorldID {
			return bad()
		}
		worldHashes[s.WorldID], worldIDs[s.WorldSHA256] = s.WorldSHA256, s.WorldID
		k := opportunity{s.WorldSHA256, s.Instrument, s.DecisionAtUTC}
		if opportunities[k] {
			return bad()
		}
		opportunities[k] = true
		s.Inputs = materialInputs(s.Inputs)
		for j, v := range s.Inputs {
			// Roster malformation is structural; individual missing/invalid
			// observations are retained and diagnosed as UNKNOWN at evaluation.
			if _, ok := features[v.FeatureID]; !ok || j > 0 && v.FeatureID == s.Inputs[j-1].FeatureID || len(v.ContentSHA256) > 64 {
				return bad()
			}
			// Invalid digest text remains diagnosable without lossy JSON normalization.
			for _, c := range v.ContentSHA256 {
				if c > 127 {
					return bad()
				}
			}
		}
		out.Samples[i] = s
	}
	return out, nil
}

func materialHash(domain string, v any) string {
	b, _ := json.Marshal(v)
	h := sha256.Sum256(append([]byte(domain+"\x00"), b...))
	return hex.EncodeToString(h[:])
}

// Design identity omits later frozen content and freeze clock. A synthetic
// replay bundle binds that design together with exact world/feature contents.
// Both clocks/identities are caller declarations, not proof of real preregistration.
func materialDesignDigest(p TrendMaterialityPlan) string {
	q := p
	q.FrozenAtUTC = 0
	q.Samples = append([]TrendMaterialitySample(nil), p.Samples...)
	for i := range q.Samples {
		q.Samples[i].WorldSHA256 = ""
		q.Samples[i].Inputs = nil
	}
	return materialHash("T324.2/materiality-design.v2", q)
}
func materialPlanDigest(p TrendMaterialityPlan) string {
	return materialHash("T324.2/materiality-synthetic-world.v2", struct {
		DesignSHA256 string
		Bundle       TrendMaterialityPlan
	}{materialDesignDigest(p), p})
}

// materialSampleReason diagnoses individual observation defects without
// silently changing the frozen denominator. A removed stale feature cannot
// rescue a missing/unusable baseline; both arms require a valid common world.
func materialSampleReason(s TrendMaterialitySample, fs []TrendMaterialityFeature) string {
	if len(s.Inputs) != len(fs) {
		return "missing_frozen_input"
	}
	for i, v := range s.Inputs {
		if !materialDigest(v.ContentSHA256) || !materialTime(v.EventAtUTC) || !materialTime(v.ObservedAtUTC) || !materialTime(v.AvailableAtUTC) || v.EventAtUTC > v.ObservedAtUTC || v.ObservedAtUTC > v.AvailableAtUTC {
			return "invalid_input_clock_or_digest"
		}
		if v.AvailableAtUTC > s.DecisionAtUTC {
			return "input_unavailable_at_decision"
		}
		// UTC seconds are bounded positive timestamps; subtraction cannot overflow.
		if s.DecisionAtUTC-v.EventAtUTC > fs[i].MaxAgeSeconds {
			return "stale_frozen_input"
		}
	}
	return ""
}
func (p TrendMaterialityPlan) Digest() (string, error) {
	q, e := materialCanonical(p)
	if e != nil {
		return "", e
	}
	return materialPlanDigest(q), nil
}
func materialKnownThesis(s TrendHypothesisStatus) bool {
	return s == TrendHypothesisSupported || s == TrendHypothesisOpposed || s == TrendHypothesisInvalidated
}

type materialSlot struct{ sample, arm string }
type materialValue struct {
	r              TrendMaterialityReceipt
	status, reason string
	bound          bool
}

func materialCheck(r TrendMaterialityReceipt, s TrendMaterialitySample, g TrendMaterialityGroup, planSHA, evaluator string, frozenAt int64, sampleReason string) materialValue {
	v := materialValue{r: r, status: "INVALID", reason: "receipt_binding"}
	if r.PlanSHA256 != planSHA || !materialDigest(r.ReceiptSHA256) || r.WorldSHA256 != s.WorldSHA256 || r.EvaluatorSHA256 != evaluator ||
		r.PropositionID != s.PropositionID || r.PropositionVersion != s.PropositionVersion || r.DecisionAtUTC != s.DecisionAtUTC ||
		!materialTime(r.AvailableAtUTC) || r.AvailableAtUTC < r.DecisionAtUTC || r.AvailableAtUTC < frozenAt {
		return v
	}
	if len(r.Inputs) > TrendMaterialityMaxFeatures {
		return v
	}
	expected := make([]TrendMaterialityInput, 0, len(s.Inputs))
	for _, f := range s.Inputs {
		if !slices.Contains(g.Removed, f.FeatureID) {
			expected = append(expected, f)
		}
	}
	if !slices.Equal(materialInputs(r.Inputs), expected) {
		v.reason = "input_set_or_pit_mismatch"
		return v
	}
	v.bound = true
	// A declared failure remains a failure. A complete outcome cannot certify
	// unusable common-world inputs even if the ablation omitted the bad feature.
	if r.Status == "COMPLETE" && sampleReason != "" {
		v.status = "UNKNOWN"
		v.reason = sampleReason
		return v
	}
	switch r.Status {
	case "FAILED", "UNKNOWN", "INVALID":
		// Failure rows cannot assert successful decision results.
		if r.Decision != "" || r.Thesis != "" || r.Risk != "" {
			return v
		}
		v.status = r.Status
		v.reason = "reported_" + r.Status
		return v
	case "COMPLETE":
		if r.Decision != "HOLD" && r.Decision != "EXIT" && r.Decision != "OBSERVE" {
			return v
		}
		if r.Risk != "CLEAR" && r.Risk != "BREACH" && r.Risk != "UNKNOWN" {
			return v
		}
		if !materialKnownThesis(r.Thesis) && r.Thesis != TrendHypothesisUnknown && r.Thesis != TrendHypothesisConflict {
			return v
		}
		if !materialKnownThesis(r.Thesis) || r.Risk == "UNKNOWN" {
			v.status = "UNKNOWN"
			v.reason = "unresolved_thesis_or_risk"
			return v
		}
		v.status = "COMPLETE"
		v.reason = "matched"
		return v
	default:
		return v
	}
}
func materialCount(c *TrendMaterialityCounts, v TrendMaterialityCell) {
	c.Expected++
	switch v.Status {
	case "COMPLETE":
		c.Matched++
		if v.DecisionChanged {
			c.DecisionChanged++
		}
		if v.ThesisChanged {
			c.ThesisChanged++
		}
		if v.RiskChanged {
			c.RiskChanged++
		}
		if v.DecisionChanged || v.ThesisChanged || v.RiskChanged {
			c.Changed++
		} else {
			c.Unchanged++
		}
	case "INVALID":
		c.Invalid++
	case "FAILED":
		c.Failed++
	case "MISSING":
		c.Missing++
	default:
		c.Unknown++
	}
}
func materialPair(b, a materialValue, s TrendMaterialitySample) TrendMaterialityCell {
	c := TrendMaterialityCell{SampleID: s.ID, Condition: s.Condition, RareRisk: s.RareRisk}
	// Explicit fixed precedence; both arm reasons are retained.
	c.Status = "COMPLETE"
	c.Reason = "matched"
	for _, status := range []string{"INVALID", "FAILED", "MISSING", "UNKNOWN"} {
		if b.status == status || a.status == status {
			c.Status = status
			c.Reason = "baseline:" + b.reason + ";ablation:" + a.reason
			return c
		}
	}
	c.DecisionChanged = b.r.Decision != a.r.Decision
	c.ThesisChanged = b.r.Thesis != a.r.Thesis
	c.RiskChanged = b.r.Risk != a.r.Risk
	return c
}

// EvaluateTrendFeatureMateriality reports matched comparisons only; the
// denominator remains the entire frozen roster for each group and stratum.
// Not-yet-visible rows are discarded before identity, payload, collision or
// rejection processing. Malformed visible input fails closed.
func EvaluateTrendFeatureMateriality(plan TrendMaterialityPlan, reviewAtUTC int64, receipts []TrendMaterialityReceipt) (TrendMaterialityReport, error) {
	p, e := materialCanonical(plan)
	if e != nil {
		return TrendMaterialityReport{}, e
	}
	if !materialTime(reviewAtUTC) || reviewAtUTC < p.FrozenAtUTC || len(receipts) > TrendMaterialityMaxReceipts {
		return TrendMaterialityReport{}, errors.New("invalid review or transport bound")
	}
	out := TrendMaterialityReport{PlanSHA256: materialPlanDigest(p), DesignSHA256: materialDesignDigest(p)}
	samples := map[string]TrendMaterialitySample{}
	sampleReasons := map[string]string{}
	groups := map[string]TrendMaterialityGroup{TrendMaterialityBaseline: {ID: TrendMaterialityBaseline}}
	protected := map[string]bool{}
	for _, f := range p.Features {
		protected[f.ID] = f.Protected
	}
	for _, s := range p.Samples {
		samples[s.ID] = s
		sampleReasons[s.ID] = materialSampleReason(s, p.Features)
	}
	for _, g := range p.Groups {
		groups[g.ID] = g
	}
	values := map[materialSlot]materialValue{}
	counts := map[materialSlot]int{}
	owners := map[string]map[materialSlot]bool{}
	for _, r := range receipts {
		if materialTime(r.AvailableAtUTC) && r.AvailableAtUTC > reviewAtUTC {
			continue
		}
		s, sok := samples[r.SampleID]
		g, gok := groups[r.ArmID]
		if !sok || !gok {
			out.RejectedVisibleReceipts++
			continue
		}
		k := materialSlot{r.SampleID, r.ArmID}
		counts[k]++
		v := materialCheck(r, s, g, out.PlanSHA256, p.EvaluatorSHA256, p.FrozenAtUTC, sampleReasons[s.ID])
		if counts[k] == 1 {
			values[k] = v
		}
		// Collect all visible, bound identities, including later duplicate slots;
		// ownership collection must not depend on transport order.
		if v.bound {
			if owners[r.ReceiptSHA256] == nil {
				owners[r.ReceiptSHA256] = map[materialSlot]bool{}
			}
			owners[r.ReceiptSHA256][k] = true
		}
	}
	for k, n := range counts {
		if n > 1 {
			values[k] = materialValue{status: "INVALID", reason: "duplicate_slot"}
		}
	}
	for _, slots := range owners {
		if len(slots) > 1 {
			for k := range slots {
				if counts[k] == 1 {
					values[k] = materialValue{status: "INVALID", reason: "shared_receipt_identity"}
				}
			}
		}
	}
	get := func(s TrendMaterialitySample, arm string) materialValue {
		if v, ok := values[materialSlot{s.ID, arm}]; ok {
			return v
		}
		if s.DecisionAtUTC > reviewAtUTC {
			return materialValue{status: "UNKNOWN", reason: "pending_decision"}
		}
		if reason := sampleReasons[s.ID]; reason != "" {
			return materialValue{status: "UNKNOWN", reason: reason}
		}
		return materialValue{status: "MISSING", reason: "missing_receipt"}
	}
	for _, g := range p.Groups {
		r := TrendMaterialityGroupReport{ID: g.ID, Removed: append([]string(nil), g.Removed...), Class: TrendMaterialityUnknown, Reason: "incomplete_or_invalid_cohort"}
		for _, f := range g.Removed {
			r.Protected = r.Protected || protected[f]
		}
		type stratum struct {
			condition string
			rare      bool
		}
		strata := map[stratum]*TrendMaterialityCounts{}
		for _, s := range p.Samples {
			c := materialPair(get(s, TrendMaterialityBaseline), get(s, g.ID), s)
			r.Cells = append(r.Cells, c)
			materialCount(&r.Counts, c)
			if s.RareRisk {
				materialCount(&r.RareRiskCounts, c)
			}
			k := stratum{s.Condition, s.RareRisk}
			if strata[k] == nil {
				strata[k] = &TrendMaterialityCounts{}
			}
			materialCount(strata[k], c)
		}
		changed, unchanged := false, false
		for k, v := range strata {
			r.Strata = append(r.Strata, TrendMaterialityStratum{k.condition, k.rare, *v})
			changed = changed || v.Changed > 0
			unchanged = unchanged || v.Changed == 0
		}
		sort.Slice(r.Strata, func(i, j int) bool {
			a, b := r.Strata[i], r.Strata[j]
			if a.Condition != b.Condition {
				return a.Condition < b.Condition
			}
			return !a.RareRisk && b.RareRisk
		})
		if out.RejectedVisibleReceipts == 0 && r.Counts.Matched == r.Counts.Expected {
			switch {
			case changed && unchanged:
				r.Class = TrendConditional
				r.Reason = "changes_in_some_frozen_strata_only"
			case changed:
				r.Class = TrendMaterial
				r.Reason = "observed_decision_thesis_or_risk_changes"
			case r.Protected && r.RareRiskCounts.Expected == 0:
				r.Reason = "protected_feature_without_rare_risk_coverage"
			default:
				r.Class = TrendRedundant
				r.Reason = "no_change_on_frozen_cohort_not_information_value"
			}
		}
		out.Groups = append(out.Groups, r)
	}
	return out, nil
}
