package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"
)

const KRASP08MaxFields = 16

type KRASP08Spec struct {
	Scope, StrategyID, Family, ParentSHA                                                                                                      string
	Version                                                                                                                                   int64
	FactorSHA, InputSHA, CombinationSHA, PolicySHA, AvailabilitySHA, CostSHA, ResearchRiskSHA, EvaluationSHA, AcceptanceSHA, RiskAuthoritySHA string
	ObservationMS, LabelMS                                                                                                                    int64
	TimeUnit                                                                                                                                  string
}
type KRASP08Change struct{ Field, Old, New string }
type KRASP08Hypothesis struct {
	Metric, Direction, ComparatorSHA, EvidenceSHA string
	MinDeltaAtoms                                 int64
}
type KRASP08Proposal struct {
	ParentSHA, NewSHA, DiffSHA, OldEvidenceSHA, PreregisteredExperimentSHA string
	ApprovedFields                                                         []string
	Diff                                                                   []KRASP08Change
	Hypothesis                                                             KRASP08Hypothesis
}
type KRASP08Report struct {
	ParentSHA, NewSHA, DiffSHA, OldInvariantSHA, NewInvariantSHA, PreservedEvidenceSHA, ExperimentSHA, Status string
	Changes                                                                                                   []KRASP08Change
	Classes, AffectedLayers                                                                                   []string
	DirectComparison, InheritedPASS, ActualRiskAuthorityChanged, ActualVerified                               bool
}

func KRASP08DigestOK(s string) bool {
	if len(s) != 64 {
		return false
	}
	b, e := hex.DecodeString(s)
	return e == nil && hex.EncodeToString(b) == s && s != "0000000000000000000000000000000000000000000000000000000000000000"
}
func KRASP08Token(s string) bool {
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
func kraSP08Hash(domain string, v any) string {
	b, _ := json.Marshal(v)
	h := sha256.Sum256(append([]byte(domain+"\x00"), b...))
	return hex.EncodeToString(h[:])
}
func KRASP08SpecOK(v KRASP08Spec) bool {
	if v.Scope != "SYNTHETIC_RESEARCH" || !KRASP08DigestOK(v.StrategyID) || !KRASP08Token(v.Family) || v.Version < 1 || v.Version > 1000000 || v.TimeUnit != "UTC_UNIX_MS" || v.ObservationMS <= 0 || v.ObservationMS > 31536000000 || v.LabelMS <= 0 || v.LabelMS > 31536000000 || (v.Version == 1 && v.ParentSHA != "") || (v.Version > 1 && !KRASP08DigestOK(v.ParentSHA)) {
		return false
	}
	for _, s := range []string{v.FactorSHA, v.InputSHA, v.CombinationSHA, v.PolicySHA, v.AvailabilitySHA, v.CostSHA, v.ResearchRiskSHA, v.EvaluationSHA, v.AcceptanceSHA, v.RiskAuthoritySHA} {
		if !KRASP08DigestOK(s) {
			return false
		}
	}
	return true
}
func KRASP08SpecSHA(v KRASP08Spec) string {
	if !KRASP08SpecOK(v) {
		return ""
	}
	return kraSP08Hash("KRASP08/spec/v1", v)
}
func KRASP08InvariantSHA(v KRASP08Spec) string {
	if !KRASP08SpecOK(v) {
		return ""
	}
	return kraSP08Hash("KRASP08/invariants/v1", []string{v.InputSHA, v.TimeUnit, strconv.FormatInt(v.ObservationMS, 10), strconv.FormatInt(v.LabelMS, 10), v.AvailabilitySHA, v.CostSHA, v.ResearchRiskSHA, v.EvaluationSHA, v.AcceptanceSHA, v.RiskAuthoritySHA})
}
func kraSP08Fields(v KRASP08Spec) []string {
	return []string{v.FactorSHA, v.InputSHA, v.CombinationSHA, v.PolicySHA, v.AvailabilitySHA, strconv.FormatInt(v.ObservationMS, 10), strconv.FormatInt(v.LabelMS, 10), v.CostSHA, v.ResearchRiskSHA, v.EvaluationSHA, v.AcceptanceSHA, v.RiskAuthoritySHA}
}
func kraSP08Names() []string {
	return []string{"FACTOR", "INPUT", "COMBINATION", "POLICY", "AVAILABILITY", "OBSERVATION", "LABEL", "COST", "RESEARCH_RISK", "EVALUATION", "ACCEPTANCE", "RISK_AUTHORITY"}
}
func KRASP08Diff(a, b KRASP08Spec) []KRASP08Change {
	if !KRASP08SpecOK(a) || !KRASP08SpecOK(b) {
		return nil
	}
	av, bv := kraSP08Fields(a), kraSP08Fields(b)
	var out []KRASP08Change
	for i, name := range kraSP08Names() {
		if av[i] != bv[i] {
			out = append(out, KRASP08Change{name, av[i], bv[i]})
		}
	}
	return out
}
func KRASP08DiffSHA(v []KRASP08Change) string {
	if len(v) == 0 || len(v) > KRASP08MaxFields {
		return ""
	}
	order := map[string]int{}
	for i, name := range kraSP08Names() {
		order[name] = i + 1
	}
	last := 0
	for _, x := range v {
		if len(x.Field) > 64 || len(x.Old) > 64 || len(x.New) > 64 || x.Old == x.New || order[x.Field] <= last {
			return ""
		}
		last = order[x.Field]
	}
	return kraSP08Hash("KRASP08/diff/v1", v)
}

// Audit is a declaration check only; digests bind caller metadata, not
// source truth or authorization. No mutation, runtime or registry access.
func KRASP08Audit(old, new KRASP08Spec, p KRASP08Proposal) (KRASP08Report, error) {
	fail := func() (KRASP08Report, error) { return KRASP08Report{}, fmt.Errorf("INVALID synthetic spec revision") }
	a, b := KRASP08SpecSHA(old), KRASP08SpecSHA(new)
	if a == "" || b == "" || p.ParentSHA != a || new.ParentSHA != a || p.NewSHA != b || old.StrategyID != new.StrategyID || old.Family != new.Family || new.Version != old.Version+1 || !KRASP08DigestOK(p.OldEvidenceSHA) || len(p.ApprovedFields) > KRASP08MaxFields || len(p.Diff) > KRASP08MaxFields || !KRASP08Token(p.Hypothesis.Metric) || p.Hypothesis.Direction != "GREATER" && p.Hypothesis.Direction != "LESS" || p.Hypothesis.MinDeltaAtoms <= 0 || p.Hypothesis.MinDeltaAtoms > 1000000000000 || !KRASP08DigestOK(p.Hypothesis.ComparatorSHA) || !KRASP08DigestOK(p.Hypothesis.EvidenceSHA) || (p.PreregisteredExperimentSHA != "" && !KRASP08DigestOK(p.PreregisteredExperimentSHA)) {
		return fail()
	}
	diff := KRASP08Diff(old, new)
	sha := KRASP08DiffSHA(diff)
	if sha == "" || sha != p.DiffSHA || KRASP08DiffSHA(p.Diff) != sha || len(diff) != len(p.Diff) {
		return fail()
	}
	allowed := map[string]bool{}
	names := map[string]bool{}
	for _, x := range kraSP08Names() {
		names[x] = true
	}
	for _, x := range p.ApprovedFields {
		if len(x) > 64 || !names[x] || allowed[x] || x == "ACCEPTANCE" || x == "RISK_AUTHORITY" {
			return fail()
		}
		allowed[x] = true
	}
	r := KRASP08Report{ParentSHA: a, NewSHA: b, DiffSHA: sha, OldInvariantSHA: KRASP08InvariantSHA(old), NewInvariantSHA: KRASP08InvariantSHA(new), PreservedEvidenceSHA: p.OldEvidenceSHA, ExperimentSHA: p.PreregisteredExperimentSHA, Status: "RESEARCH_REVISION_DECLARED", Changes: append([]KRASP08Change(nil), diff...)}
	classes := map[string]bool{}
	affected := map[string]bool{}
	for i, x := range diff {
		if x != p.Diff[i] || !allowed[x.Field] || x.Field == "ACCEPTANCE" || x.Field == "RISK_AUTHORITY" {
			return fail()
		}
		affected["EVALUATION"] = true
		switch x.Field {
		case "FACTOR", "INPUT":
			classes["FACTOR_EDIT"] = true
			affected["FACTOR"] = true
			affected["COMBINATION"] = true
			affected["POLICY"] = true
		case "COMBINATION":
			classes["COMBINATION_REFIT"] = true
			affected["COMBINATION"] = true
			affected["POLICY"] = true
		case "POLICY":
			classes["HYPOTHETICAL_DECISION_CHANGE"] = true
			affected["POLICY"] = true
		case "AVAILABILITY", "OBSERVATION", "LABEL":
			classes["TIMING_CHANGE"] = true
			affected["TIME"] = true
			affected["FACTOR"] = true
			affected["COMBINATION"] = true
			affected["POLICY"] = true
		case "COST", "RESEARCH_RISK", "EVALUATION":
			classes["EVALUATION_CHANGE"] = true
			affected["RISK_COST"] = true
		default:
			return fail()
		}
	}
	for _, x := range []string{"FACTOR_EDIT", "COMBINATION_REFIT", "TIMING_CHANGE", "HYPOTHETICAL_DECISION_CHANGE", "EVALUATION_CHANGE"} {
		if classes[x] {
			r.Classes = append(r.Classes, x)
		}
	}
	for _, x := range []string{"TIME", "FACTOR", "COMBINATION", "POLICY", "RISK_COST", "EVALUATION"} {
		if affected[x] {
			r.AffectedLayers = append(r.AffectedLayers, x)
		}
	}
	r.DirectComparison = r.OldInvariantSHA == r.NewInvariantSHA
	if !r.DirectComparison {
		r.Status = "HOLD_NEW_PREREGISTERED_EXPERIMENT_REQUIRED"
		if p.PreregisteredExperimentSHA != "" {
			r.Status = "NEW_EXPERIMENT_DECLARED_NOT_VERIFIED"
		}
	}
	return r, nil
}
