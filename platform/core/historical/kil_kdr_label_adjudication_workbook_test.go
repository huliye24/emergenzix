package historical

import "testing"

func kd02Evidence(id, source, claim string) KILKDRKD02Evidence {
	return KILKDRKD02Evidence{EvidenceID: id, Source: source, Task: "label", Context: "ctx",
		Version: "v1", Claim: claim, Independent: true, Role: "source"}
}

func kd02Case(evidence []KILKDRKD02Evidence, reviewers []KILKDRKD02ReviewerEvidence) KILKDRKD02Case {
	return KILKDRKD02Case{CaseID: "case1", LabelID: "label1", Task: "label", Context: "ctx",
		OriginalVersion: "v1", Evidence: evidence, Reviewers: reviewers}
}

func kd02Reviewer(id, source, verdict string) KILKDRKD02ReviewerEvidence {
	return KILKDRKD02ReviewerEvidence{ReviewerID: id, Source: source, Task: "label", Context: "ctx",
		Version: "v1", Verdict: verdict, Independent: true, Role: "human"}
}

func TestKILKDRKD02ModelOnlyConsensusIsNotVerified(t *testing.T) {
	d := KILKDRKD02Analyze(kd02Case([]KILKDRKD02Evidence{kd02Evidence("e1", "model-a", "keep")}, nil))
	if d.Status != KILKDRKD02StatusNeedsReview {
		t.Fatalf("model-only consensus must need review, got %s", d.Status)
	}
}

func TestKILKDRKD02IndependentCounterexampleIsConflict(t *testing.T) {
	c := kd02Case([]KILKDRKD02Evidence{kd02Evidence("e1", "source-a", "keep")},
		[]KILKDRKD02ReviewerEvidence{kd02Reviewer("r1", "independent-math", "oppose")})
	d := KILKDRKD02Analyze(c)
	if d.Status != KILKDRKD02StatusConflict {
		t.Fatalf("expected CONFLICT, got %s", d.Status)
	}
	if len(d.Views) != 2 || len(d.Versions) != 1 || d.Versions[0] != "v1" {
		t.Fatalf("both views and original version must be retained: %+v", d)
	}
}

func TestKILKDRKD02ConflictingObservations(t *testing.T) {
	c := kd02Case([]KILKDRKD02Evidence{
		kd02Evidence("e1", "source-a", "keep"),
		kd02Evidence("e2", "source-b", "drop"),
	}, nil)
	if d := KILKDRKD02Analyze(c); d.Status != KILKDRKD02StatusConflict {
		t.Fatalf("contradictory evidence must conflict, got %s", d.Status)
	}
}

func TestKILKDRKD02SameSourceReviewerNotIndependent(t *testing.T) {
	c := kd02Case([]KILKDRKD02Evidence{kd02Evidence("e1", "source-a", "keep")},
		[]KILKDRKD02ReviewerEvidence{kd02Reviewer("r1", "source-a", "support")})
	d := KILKDRKD02Analyze(c)
	if d.Status != KILKDRKD02StatusNeedsReview || d.Quarantine {
		t.Fatalf("same-source reviewer must need review and not verify: %+v", d)
	}
}

func TestKILKDRKD02StaleAndNoReviewEvidence(t *testing.T) {
	stale := kd02Reviewer("r1", "independent-1", "support")
	stale.Version = "v0"
	c := kd02Case([]KILKDRKD02Evidence{kd02Evidence("e1", "source-a", "keep")},
		[]KILKDRKD02ReviewerEvidence{stale})
	if d := KILKDRKD02Analyze(c); d.Status != KILKDRKD02StatusNeedsReview {
		t.Fatalf("stale reviewer must need review, got %s", d.Status)
	}
	noReview := kd02Case(nil, nil)
	if d := KILKDRKD02Analyze(noReview); d.Status != KILKDRKD02StatusUnknown {
		t.Fatalf("no evidence/review must be unknown, got %s", d.Status)
	}
}

func TestKILKDRKD02VerifiedAndHighImpactQuarantine(t *testing.T) {
	c := kd02Case([]KILKDRKD02Evidence{kd02Evidence("e1", "source-a", "keep")},
		[]KILKDRKD02ReviewerEvidence{kd02Reviewer("r1", "independent-1", "support")})
	d := KILKDRKD02Analyze(c)
	if d.Status != KILKDRKD02StatusVerified {
		t.Fatalf("independent support should verify, got %s", d.Status)
	}
	high := kd02Case([]KILKDRKD02Evidence{kd02Evidence("e1", "model-a", "keep")}, nil)
	high.HighImpact = true
	d = KILKDRKD02Analyze(high)
	if !d.Quarantine || d.Status != KILKDRKD02StatusNeedsReview {
		t.Fatalf("unsupported high-impact label must stay quarantined: %+v", d)
	}
}
