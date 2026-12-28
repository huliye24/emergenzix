package historical

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"sort"
	"strings"
)

const (
	KILKDRKD02StatusVerified          = "VERIFIED"
	KILKDRKD02StatusConflict          = "CONFLICT"
	KILKDRKD02StatusNeedsReview       = "NEEDS_REVIEW"
	KILKDRKD02StatusUnknown           = "UNKNOWN"
	KILKDRKD02StatusInvalid           = "INVALID"
	KILKDRKD02MaxEvidence             = 64
	KILKDRKD02MaxReviewers            = 32
	KILKDRKD02MaxTime           int64 = 253402300799999
)
const KILKDRKD02Authority = "SYNTHETIC_CONSISTENCY_ONLY_REAL_IDENTITY_RIGHTS_HOLD"

type KILKDRKD02Evidence struct {
	EvidenceID, Source, Task, Context, Version, Claim string
	Independent                                       bool
	Role                                              string
	Group, LabelID, ProposalSHA, EvidenceSHA          string
	ObservedAt, AvailableAt                           int64
}
type KILKDRKD02ReviewerEvidence struct {
	ReviewerID, Source, Task, Context, Version, Verdict                  string
	Independent                                                          bool
	Role                                                                 string
	Group, LabelID, ProposalSHA, ReviewedClaim, ReviewOfSHA, EvidenceSHA string
	ReviewedAt, AvailableAt                                              int64
}
type KILKDRKD02SourceSlot struct{ EvidenceID, Source, Group, Role string }
type KILKDRKD02ReviewerSlot struct{ ReviewerID, Source, Group, Role string }
type KILKDRKD02Case struct {
	CaseID, LabelID, Task, Context, OriginalVersion                         string
	HighImpact                                                              bool
	Evidence                                                                []KILKDRKD02Evidence
	Reviewers                                                               []KILKDRKD02ReviewerEvidence
	ProposalSHA, ProposalClaim, Partition, Usage, Severity, ExpectedPlanSHA string
	FrozenAt, Cutoff                                                        int64
	MinIndependentSupport                                                   int
	SourceRoster                                                            []KILKDRKD02SourceSlot
	ReviewerRoster                                                          []KILKDRKD02ReviewerSlot
}
type KILKDRKD02Decision struct {
	CaseID, LabelID, Status                                                                    string
	Quarantine                                                                                 bool // synthetic queue state only, never real label release
	Reasons, SourceIDs, ReviewerIDs, Versions, Views                                           []string
	OriginalVersion, Authority, PlanSHA, SnapshotSHA, ReviewPriority                           string
	ExpectedSources, ObservedSources, ExpectedReviewers, ObservedReviewers, IndependentSupport int
	// ActualReleaseAllowed is intentionally always false.
	ActualReleaseAllowed bool
}

func KILKDRKD02ID(v string) bool {
	if len(v) == 0 || len(v) > 128 || strings.TrimSpace(v) != v {
		return false
	}
	for _, c := range []byte(v) {
		if c < 33 || c > 126 {
			return false
		}
	}
	return true
}
func KILKDRKD02Group(v string) bool {
	if !KILKDRKD02ID(v) || v != strings.ToLower(v) {
		return false
	}
	for _, c := range []byte(v) {
		if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-' || c == '_' || c == '.' || c == ':') {
			return false
		}
	}
	return true
}
func KILKDRKD02Claim(v string) bool {
	if len(v) == 0 || len(v) > 256 || strings.TrimSpace(v) != v {
		return false
	}
	for _, c := range []byte(v) {
		if c < 32 || c > 126 {
			return false
		}
	}
	return true
}
func KILKDRKD02SHA(v string) bool {
	if len(v) != 64 || v == strings.Repeat("0", 64) {
		return false
	}
	for _, c := range []byte(v) {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}
func KILKDRKD02Time(v int64) bool { return v > 0 && v <= KILKDRKD02MaxTime }
func KILKDRKD02SourceRole(v string) bool {
	return v == "OBSERVATION" || v == "MATHEMATICAL" || v == "MODEL"
}
func KILKDRKD02ReviewRole(v string) bool {
	return v == "HUMAN_REVIEW" || v == "INDEPENDENT_MATH" || v == "KTB_REVIEW"
}
func KILKDRKD02Hash(v any) string {
	b, e := json.Marshal(v)
	if e != nil {
		return ""
	}
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// KILKDRKD02PlanSHA binds preregistered caller synthetic case identity,
// source/reviewer rosters and review policy. It excludes subsequent receipts;
// this digest does not authenticate the asserted freeze clock or reviewers.
func KILKDRKD02PlanSHA(c KILKDRKD02Case) string {
	for _, v := range []string{c.CaseID, c.LabelID, c.Task, c.Context, c.OriginalVersion} {
		if !KILKDRKD02ID(v) {
			return ""
		}
	}
	if !KILKDRKD02SHA(c.ProposalSHA) || !KILKDRKD02Claim(c.ProposalClaim) || !(c.Partition == "TRAIN" || c.Partition == "DEV") || c.Usage != "SYNTHETIC_OFFLINE_RESEARCH" || !(c.Severity == "LOW" || c.Severity == "MEDIUM" || c.Severity == "HIGH") || c.HighImpact != (c.Severity == "HIGH") || !KILKDRKD02Time(c.FrozenAt) || !KILKDRKD02Time(c.Cutoff) || c.Cutoff < c.FrozenAt || len(c.SourceRoster) == 0 || len(c.SourceRoster) > KILKDRKD02MaxEvidence || len(c.ReviewerRoster) == 0 || len(c.ReviewerRoster) > KILKDRKD02MaxReviewers || c.MinIndependentSupport <= 0 || c.MinIndependentSupport > len(c.ReviewerRoster) {
		return ""
	}
	ids := map[string]bool{}
	groups := map[string]bool{}
	sources := map[string]bool{}
	for _, v := range c.SourceRoster {
		if !KILKDRKD02ID(v.EvidenceID) || ids[v.EvidenceID] || !KILKDRKD02Group(v.Source) || !KILKDRKD02Group(v.Group) || !KILKDRKD02SourceRole(v.Role) {
			return ""
		}
		ids[v.EvidenceID] = true
		groups[v.Group] = true
		sources[v.Source] = true
	}
	reviews := map[string]bool{}
	reviewGroups := map[string]bool{}
	for _, v := range c.ReviewerRoster {
		if !KILKDRKD02ID(v.ReviewerID) || ids[v.ReviewerID] || reviews[v.ReviewerID] || !KILKDRKD02Group(v.Source) || !KILKDRKD02Group(v.Group) || !KILKDRKD02ReviewRole(v.Role) || groups[v.Group] || sources[v.Source] || reviewGroups[v.Group] || reviewGroups[v.Source] || sources[v.Group] || groups[v.Source] {
			return ""
		}
		reviews[v.ReviewerID] = true
		reviewGroups[v.Group] = true
		sources[v.Source] = true
	}
	c.SourceRoster = append([]KILKDRKD02SourceSlot(nil), c.SourceRoster...)
	sort.Slice(c.SourceRoster, func(i, j int) bool { return c.SourceRoster[i].EvidenceID < c.SourceRoster[j].EvidenceID })
	c.ReviewerRoster = append([]KILKDRKD02ReviewerSlot(nil), c.ReviewerRoster...)
	sort.Slice(c.ReviewerRoster, func(i, j int) bool { return c.ReviewerRoster[i].ReviewerID < c.ReviewerRoster[j].ReviewerID })
	c.Evidence = nil
	c.Reviewers = nil
	c.ExpectedPlanSHA = ""
	return KILKDRKD02Hash(struct {
		Domain string
		Case   KILKDRKD02Case
	}{"KILKDRKD02/plan/v1", c})
}

// EvidenceSetSHA is a canonical digest of actual caller-supplied synthetic
// source receipts. A reviewer must bind exactly one version of this set and
// the proposal/label/claim; it is not proof of source authenticity.
func KILKDRKD02EvidenceSetSHA(items []KILKDRKD02Evidence) string {
	if len(items) == 0 || len(items) > KILKDRKD02MaxEvidence {
		return ""
	}
	xs := append([]KILKDRKD02Evidence(nil), items...)
	sort.Slice(xs, func(i, j int) bool { return xs[i].EvidenceID < xs[j].EvidenceID })
	for i, v := range xs {
		for _, s := range []string{v.EvidenceID, v.Task, v.Context, v.Version, v.LabelID} {
			if !KILKDRKD02ID(s) {
				return ""
			}
		}
		if !KILKDRKD02Group(v.Source) || !KILKDRKD02Group(v.Group) || !KILKDRKD02SourceRole(v.Role) || !KILKDRKD02Claim(v.Claim) || !KILKDRKD02SHA(v.ProposalSHA) || !KILKDRKD02SHA(v.EvidenceSHA) || !KILKDRKD02Time(v.ObservedAt) || !KILKDRKD02Time(v.AvailableAt) || v.ObservedAt > v.AvailableAt || i > 0 && xs[i-1].EvidenceID == v.EvidenceID {
			return ""
		}
	}
	return KILKDRKD02Hash(struct {
		Domain   string
		Evidence []KILKDRKD02Evidence
	}{"KILKDRKD02/evidence/v1", xs})
}

// Pure bounded defensive queue. VERIFIED means only that the caller's
// synthetic evidence/independent-role declarations are internally consistent.
// Authenticity, source permission and real label release are always HOLD.
func KILKDRKD02Analyze(c KILKDRKD02Case) KILKDRKD02Decision {
	invalid := KILKDRKD02Decision{Status: KILKDRKD02StatusInvalid, Quarantine: true, Authority: KILKDRKD02Authority, Reasons: []string{"invalid_case_or_evidence"}}
	if len(c.Evidence) > KILKDRKD02MaxEvidence*2 || len(c.Reviewers) > KILKDRKD02MaxReviewers*2 {
		return invalid
	}
	plan := KILKDRKD02PlanSHA(c)
	if plan == "" {
		return invalid
	}
	d := KILKDRKD02Decision{CaseID: c.CaseID, LabelID: c.LabelID, OriginalVersion: c.OriginalVersion, Status: KILKDRKD02StatusUnknown, Quarantine: true, Authority: KILKDRKD02Authority, ExpectedSources: len(c.SourceRoster), ExpectedReviewers: len(c.ReviewerRoster), ReviewPriority: c.Severity, Versions: []string{c.OriginalVersion}}
	if c.ExpectedPlanSHA == "" {
		d.Reasons = []string{"missing_frozen_plan"}
		return d
	}
	if c.ExpectedPlanSHA != plan {
		return invalid
	}
	d.PlanSHA = plan
	sourceRoster := map[string]KILKDRKD02SourceSlot{}
	for _, v := range c.SourceRoster {
		sourceRoster[v.EvidenceID] = v
	}
	reviewerRoster := map[string]KILKDRKD02ReviewerSlot{}
	for _, v := range c.ReviewerRoster {
		reviewerRoster[v.ReviewerID] = v
	}
	reasons := map[string]bool{}
	seenIDs := map[string]bool{}
	seenSHA := map[string]bool{}
	valid := []KILKDRKD02Evidence{}
	validReview := []KILKDRKD02ReviewerEvidence{}
	conflict := false
	actualSource := false
	latestEvidence := c.FrozenAt
	for _, v := range c.Evidence {
		if v.AvailableAt > c.Cutoff {
			continue
		} // future payload cannot influence past queue
		r, ok := sourceRoster[v.EvidenceID]
		for _, w := range []string{v.EvidenceID, v.Task, v.Context, v.Version, v.LabelID} {
			if !KILKDRKD02ID(w) {
				return invalid
			}
		}
		if !KILKDRKD02Group(v.Source) || !KILKDRKD02Group(v.Group) || !KILKDRKD02SourceRole(v.Role) || !KILKDRKD02SHA(v.ProposalSHA) {
			return invalid
		}
		if !ok || seenIDs[v.EvidenceID] || !KILKDRKD02Claim(v.Claim) || !KILKDRKD02SHA(v.EvidenceSHA) || seenSHA[v.EvidenceSHA] ||
			!KILKDRKD02Time(v.ObservedAt) || !KILKDRKD02Time(v.AvailableAt) || v.AvailableAt < v.ObservedAt {
			return invalid
		}
		seenIDs[v.EvidenceID] = true
		seenSHA[v.EvidenceSHA] = true
		if v.Source != r.Source || v.Group != r.Group || v.Role != r.Role || v.Task != c.Task || v.Context != c.Context || v.Version != c.OriginalVersion || v.LabelID != c.LabelID || v.ProposalSHA != c.ProposalSHA {
			reasons["stale_or_mismatched_source:"+v.EvidenceID] = true
			continue
		}
		// The source role is a declaration. Model claims never count as proof.
		if v.Role != "MODEL" {
			actualSource = true
		}
		if v.Claim != c.ProposalClaim {
			conflict = true
		}
		if v.AvailableAt > latestEvidence {
			latestEvidence = v.AvailableAt
		}
		valid = append(valid, v)
		d.SourceIDs = append(d.SourceIDs, v.EvidenceID)
		d.Views = append(d.Views, "source:"+v.EvidenceID+":"+v.Claim)
	}
	d.ObservedSources = len(valid)
	if d.ObservedSources != d.ExpectedSources {
		reasons["missing_source_evidence"] = true
	}
	if !actualSource {
		reasons["no_nonmodel_source"] = true
	}
	evidenceSet := KILKDRKD02EvidenceSetSHA(valid)
	for _, v := range c.Reviewers {
		if v.AvailableAt > c.Cutoff {
			continue
		}
		r, ok := reviewerRoster[v.ReviewerID]
		for _, w := range []string{v.ReviewerID, v.Task, v.Context, v.Version, v.LabelID, v.Role} {
			if !KILKDRKD02ID(w) {
				return invalid
			}
		}
		if !KILKDRKD02Group(v.Source) || !KILKDRKD02Group(v.Group) || !KILKDRKD02SHA(v.ProposalSHA) {
			return invalid
		}
		if !ok || seenIDs[v.ReviewerID] || !KILKDRKD02SHA(v.EvidenceSHA) || seenSHA[v.EvidenceSHA] || !KILKDRKD02SHA(v.ReviewOfSHA) || !KILKDRKD02Claim(v.ReviewedClaim) || !KILKDRKD02Time(v.ReviewedAt) || !KILKDRKD02Time(v.AvailableAt) || v.AvailableAt < v.ReviewedAt || !(v.Verdict == "support" || v.Verdict == "oppose" || v.Verdict == "unknown") {
			return invalid
		}
		seenIDs[v.ReviewerID] = true
		seenSHA[v.EvidenceSHA] = true
		if !v.Independent || v.Role != r.Role || v.Source != r.Source || v.Group != r.Group || v.Task != c.Task || v.Context != c.Context || v.Version != c.OriginalVersion || v.LabelID != c.LabelID || v.ProposalSHA != c.ProposalSHA || v.ReviewedClaim != c.ProposalClaim || v.ReviewOfSHA != evidenceSet || v.ReviewedAt < latestEvidence {
			reasons["stale_or_unbound_reviewer:"+v.ReviewerID] = true
			continue
		}
		validReview = append(validReview, v)
		d.ReviewerIDs = append(d.ReviewerIDs, v.ReviewerID)
		d.Views = append(d.Views, "reviewer:"+v.ReviewerID+":"+v.Verdict)
		if v.Verdict == "oppose" {
			conflict = true
		}
		if v.Verdict == "support" {
			d.IndependentSupport++
		}
	}
	d.ObservedReviewers = len(validReview)
	if d.IndependentSupport < c.MinIndependentSupport {
		reasons["insufficient_independent_support"] = true
	}
	if conflict {
		reasons["conflicting_claim_or_counterexample"] = true
		d.Status = KILKDRKD02StatusConflict
	} else if d.ObservedSources == 0 {
		d.Status = KILKDRKD02StatusUnknown
	} else if len(reasons) > 0 {
		d.Status = KILKDRKD02StatusNeedsReview
	} else {
		d.Status = KILKDRKD02StatusVerified
		d.Quarantine = c.HighImpact
	}
	for r := range reasons {
		d.Reasons = append(d.Reasons, r)
	}
	sort.Strings(d.Reasons)
	sort.Strings(d.SourceIDs)
	sort.Strings(d.ReviewerIDs)
	sort.Strings(d.Views)
	sort.Slice(valid, func(i, j int) bool { return valid[i].EvidenceID < valid[j].EvidenceID })
	sort.Slice(validReview, func(i, j int) bool { return validReview[i].ReviewerID < validReview[j].ReviewerID })
	d.SnapshotSHA = KILKDRKD02Hash(struct {
		Domain    string
		Decision  KILKDRKD02Decision
		Sources   []KILKDRKD02Evidence
		Reviewers []KILKDRKD02ReviewerEvidence
	}{"KILKDRKD02/decision/v1", d, valid, validReview})
	return d
}
