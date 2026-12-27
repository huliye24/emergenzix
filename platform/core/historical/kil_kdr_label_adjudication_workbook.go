package historical

import (
	"sort"
	"strings"
)

// KIL-KDR v0 KD02: bounded human/independent review queue for label evidence
// conflicts. It never mutates labels, contacts reviewers, publishes, or treats
// a majority of model opinions as fact.

const (
	KILKDRKD02StatusVerified    = "VERIFIED"
	KILKDRKD02StatusConflict    = "CONFLICT"
	KILKDRKD02StatusNeedsReview = "NEEDS_REVIEW"
	KILKDRKD02StatusUnknown     = "UNKNOWN"
	KILKDRKD02StatusInvalid     = "INVALID"
)

const (
	KILKDRKD02MaxEvidence  = 64
	KILKDRKD02MaxReviewers = 32
)

type KILKDRKD02Evidence struct {
	EvidenceID  string
	Source      string
	Task        string
	Context     string
	Version     string
	Claim       string
	Independent bool
	Role        string
}

type KILKDRKD02ReviewerEvidence struct {
	ReviewerID  string
	Source      string
	Task        string
	Context     string
	Version     string
	Verdict     string // support / oppose / unknown
	Independent bool
	Role        string
}

type KILKDRKD02Case struct {
	CaseID          string
	LabelID         string
	Task            string
	Context         string
	OriginalVersion string
	HighImpact      bool
	Evidence        []KILKDRKD02Evidence
	Reviewers       []KILKDRKD02ReviewerEvidence
}

type KILKDRKD02Decision struct {
	CaseID      string
	LabelID     string
	Status      string
	Quarantine  bool
	Reasons     []string
	SourceIDs   []string
	ReviewerIDs []string
	Versions    []string
	Views       []string
}

func KILKDRKD02Analyze(c KILKDRKD02Case) KILKDRKD02Decision {
	d := KILKDRKD02Decision{CaseID: c.CaseID, LabelID: c.LabelID, Status: KILKDRKD02StatusUnknown}
	if strings.TrimSpace(c.CaseID) == "" || strings.TrimSpace(c.LabelID) == "" ||
		strings.TrimSpace(c.OriginalVersion) == "" || len(c.Evidence) > KILKDRKD02MaxEvidence ||
		len(c.Reviewers) > KILKDRKD02MaxReviewers {
		d.Status = KILKDRKD02StatusInvalid
		d.Reasons = append(d.Reasons, "invalid_case_or_bounds")
		return d
	}
	sourceSet := make(map[string]struct{}, len(c.Evidence))
	evidenceSources := make(map[string]struct{}, len(c.Evidence))
	evidenceVersions := make(map[string]struct{})
	claims := make(map[string]struct{})
	for _, e := range c.Evidence {
		if e.EvidenceID == "" || e.Source == "" || e.Task == "" || e.Context == "" || e.Version == "" {
			d.Reasons = append(d.Reasons, "incomplete_evidence:"+e.EvidenceID)
			continue
		}
		if e.Task != c.Task || e.Context != c.Context || e.Version != c.OriginalVersion {
			d.Reasons = append(d.Reasons, "evidence_task_context_version_mismatch:"+e.EvidenceID)
			continue
		}
		sourceSet[e.EvidenceID] = struct{}{}
		evidenceSources[strings.ToLower(strings.TrimSpace(e.Source))] = struct{}{}
		d.SourceIDs = append(d.SourceIDs, e.EvidenceID)
		evidenceVersions[e.Version] = struct{}{}
		claims[e.Claim] = struct{}{}
		d.Views = append(d.Views, "source:"+e.EvidenceID+":"+e.Claim)
	}
	reviewerSources := make(map[string]struct{})
	verdicts := make(map[string]int)
	for _, r := range c.Reviewers {
		if r.ReviewerID == "" || r.Source == "" || r.Task == "" || r.Context == "" || r.Version == "" || r.Verdict == "" {
			d.Reasons = append(d.Reasons, "incomplete_reviewer:"+r.ReviewerID)
			continue
		}
		if r.Task != c.Task || r.Context != c.Context || r.Version != c.OriginalVersion {
			d.Reasons = append(d.Reasons, "reviewer_task_context_version_mismatch:"+r.ReviewerID)
			continue
		}
		if !r.Independent {
			d.Reasons = append(d.Reasons, "reviewer_not_independent:"+r.ReviewerID)
			continue
		}
		if _, same := evidenceSources[strings.ToLower(strings.TrimSpace(r.Source))]; same {
			d.Reasons = append(d.Reasons, "reviewer_same_source:"+r.ReviewerID)
			continue
		}
		reviewerSources[r.ReviewerID] = struct{}{}
		d.ReviewerIDs = append(d.ReviewerIDs, r.ReviewerID)
		d.Views = append(d.Views, "reviewer:"+r.ReviewerID+":"+r.Verdict)
		verdicts[strings.ToLower(strings.TrimSpace(r.Verdict))]++
	}
	sort.Strings(d.SourceIDs)
	sort.Strings(d.ReviewerIDs)
	for v := range evidenceVersions {
		d.Versions = append(d.Versions, v)
	}
	sort.Strings(d.Versions)
	sort.Strings(d.Views)
	unique := func(s []string) []string {
		out := make([]string, 0, len(s))
		seen := map[string]struct{}{}
		for _, x := range s {
			if _, ok := seen[x]; ok {
				continue
			}
			seen[x] = struct{}{}
			out = append(out, x)
		}
		sort.Strings(out)
		return out
	}
	d.Reasons = unique(d.Reasons)
	if d.Status == KILKDRKD02StatusInvalid {
		return d
	}
	// Any incompatible/stale or missing evidence prevents a verified decision.
	if len(d.Reasons) > 0 {
		if c.HighImpact {
			d.Quarantine = true
		}
		d.Status = KILKDRKD02StatusNeedsReview
		return d
	}
	if len(c.Evidence) == 0 || len(sourceSet) == 0 {
		d.Status = KILKDRKD02StatusUnknown
		if c.HighImpact {
			d.Quarantine = true
		}
		return d
	}
	if len(claims) > 1 {
		d.Status = KILKDRKD02StatusConflict
		if c.HighImpact {
			d.Quarantine = true
		}
		return d
	}
	if len(reviewerSources) == 0 {
		// Model-only consensus is not independent review evidence.
		d.Status = KILKDRKD02StatusNeedsReview
		if c.HighImpact {
			d.Quarantine = true
		}
		return d
	}
	if verdicts["oppose"] > 0 {
		d.Status = KILKDRKD02StatusConflict
		if c.HighImpact {
			d.Quarantine = true
		}
		return d
	}
	if verdicts["support"] > 0 && len(reviewerSources) > 0 && len(claims) == 1 {
		d.Status = KILKDRKD02StatusVerified
		return d
	}
	d.Status = KILKDRKD02StatusNeedsReview
	if c.HighImpact {
		d.Quarantine = true
	}
	return d
}
