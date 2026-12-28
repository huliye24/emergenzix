package historical

import (
	"reflect"
	"testing"
)

func TestKILKDRKD02OldFalseVerified(t *testing.T) {
	c := KILKDRKD02Case{CaseID: "case", LabelID: "label", Task: "task", Context: "ctx", OriginalVersion: "v1", Evidence: []KILKDRKD02Evidence{{EvidenceID: "e", Source: "source", Task: "task", Context: "ctx", Version: "v1", Claim: ""}}, Reviewers: []KILKDRKD02ReviewerEvidence{{ReviewerID: "r", Source: "model", Task: "task", Context: "ctx", Version: "v1", Verdict: "support", Independent: true, Role: "model"}}}
	d := KILKDRKD02Analyze(c)
	if d.Status == "VERIFIED" || !d.Quarantine {
		t.Errorf("unsupported model-only claim escaped: %+v", d)
	}
	c.HighImpact = true
	c.CaseID = ""
	d = KILKDRKD02Analyze(c)
	if !d.Quarantine {
		t.Errorf("invalid high-impact not quarantined: %+v", d)
	}
}

func KILKDRKD02Fixture() KILKDRKD02Case {
	c := KILKDRKD02Case{CaseID: "case", LabelID: "label", Task: "task", Context: "ctx", OriginalVersion: "v1", ProposalSHA: KILKDRKD02Hash("proposal"), ProposalClaim: "keep", Partition: "TRAIN", Usage: "SYNTHETIC_OFFLINE_RESEARCH", Severity: "LOW", FrozenAt: 10, Cutoff: 100, MinIndependentSupport: 1, SourceRoster: []KILKDRKD02SourceSlot{{"e1", "source-a", "group-a", "OBSERVATION"}, {"e2", "source-b", "group-b", "MATHEMATICAL"}}, ReviewerRoster: []KILKDRKD02ReviewerSlot{{"r1", "review-a", "review-group-a", "HUMAN_REVIEW"}, {"r2", "review-b", "review-group-b", "INDEPENDENT_MATH"}}}
	for i, v := range c.SourceRoster {
		c.Evidence = append(c.Evidence, KILKDRKD02Evidence{EvidenceID: v.EvidenceID, Source: v.Source, Group: v.Group, Role: v.Role, Task: c.Task, Context: c.Context, Version: c.OriginalVersion, LabelID: c.LabelID, ProposalSHA: c.ProposalSHA, Claim: c.ProposalClaim, EvidenceSHA: KILKDRKD02Hash(v.EvidenceID), ObservedAt: int64(15 + i), AvailableAt: int64(20 + i)})
	}
	c = KILKDRKD02Bind(c)
	for i, v := range c.ReviewerRoster {
		c.Reviewers = append(c.Reviewers, KILKDRKD02ReviewerEvidence{ReviewerID: v.ReviewerID, Source: v.Source, Group: v.Group, Role: v.Role, Task: c.Task, Context: c.Context, Version: c.OriginalVersion, LabelID: c.LabelID, ProposalSHA: c.ProposalSHA, ReviewedClaim: c.ProposalClaim, ReviewOfSHA: KILKDRKD02EvidenceSetSHA(c.Evidence), EvidenceSHA: KILKDRKD02Hash(v.ReviewerID), ReviewedAt: int64(30 + i), AvailableAt: int64(40 + i), Independent: true, Verdict: "support"})
	}
	return c
}
func KILKDRKD02Bind(c KILKDRKD02Case) KILKDRKD02Case {
	c.ExpectedPlanSHA = KILKDRKD02PlanSHA(c)
	return c
}
func TestKILKDRKD02FrozenSyntheticSupport(t *testing.T) {
	c := KILKDRKD02Fixture()
	d := KILKDRKD02Analyze(c)
	if d.Status != "VERIFIED" || d.Quarantine || d.ActualReleaseAllowed || d.Authority != KILKDRKD02Authority || d.IndependentSupport != 2 || d.ExpectedSources != 2 || d.SnapshotSHA == "" || len(d.Views) != 4 {
		t.Fatal(d)
	}
	c.Evidence[0], c.Evidence[1] = c.Evidence[1], c.Evidence[0]
	c.Reviewers[0], c.Reviewers[1] = c.Reviewers[1], c.Reviewers[0]
	c.SourceRoster[0], c.SourceRoster[1] = c.SourceRoster[1], c.SourceRoster[0]
	c.ReviewerRoster[0], c.ReviewerRoster[1] = c.ReviewerRoster[1], c.ReviewerRoster[0]
	if d2 := KILKDRKD02Analyze(c); !reflect.DeepEqual(d, d2) || c.Evidence[0].EvidenceID != "e2" || c.SourceRoster[0].EvidenceID != "e2" {
		t.Fatal(d2)
	}
	c.HighImpact = true
	c.Severity = "HIGH"
	c = KILKDRKD02Bind(c)
	if d := KILKDRKD02Analyze(c); d.Status != "VERIFIED" || !d.Quarantine || d.ActualReleaseAllowed {
		t.Fatal(d)
	}
}
func TestKILKDRKD02ReviewRoleAndSameSource(t *testing.T) {
	c := KILKDRKD02Fixture()
	c.Reviewers = c.Reviewers[:1]
	c.Reviewers[0].Role = "MODEL"
	if d := KILKDRKD02Analyze(c); d.Status != "NEEDS_REVIEW" || !d.Quarantine || d.IndependentSupport != 0 {
		t.Fatal(d)
	}
	c = KILKDRKD02Fixture()
	c.ReviewerRoster[0].Group = c.SourceRoster[0].Group
	c = KILKDRKD02Bind(c)
	if d := KILKDRKD02Analyze(c); d.Status != "INVALID" || !d.Quarantine {
		t.Fatal(d)
	}
	c = KILKDRKD02Fixture()
	c.Reviewers = c.Reviewers[:1]
	c.Reviewers[0].Source = c.Evidence[0].Source
	if d := KILKDRKD02Analyze(c); d.Status != "NEEDS_REVIEW" || !d.Quarantine {
		t.Fatal(d)
	}
	c = KILKDRKD02Fixture()
	c.MinIndependentSupport = 2
	c = KILKDRKD02Bind(c)
	c.Reviewers = c.Reviewers[:1]
	if d := KILKDRKD02Analyze(c); d.Status != "NEEDS_REVIEW" || !d.Quarantine {
		t.Fatal(d)
	}
}
func TestKILKDRKD02CounterexampleSurvivesStale(t *testing.T) {
	c := KILKDRKD02Fixture()
	c.Reviewers[0].Verdict = "oppose"
	c.Reviewers[1].Version = "old"
	if d := KILKDRKD02Analyze(c); d.Status != "CONFLICT" || !d.Quarantine || len(d.Views) != 3 {
		t.Fatal(d)
	}
	c = KILKDRKD02Fixture()
	c.Evidence[0].Claim = "drop"
	c.Reviewers = nil
	if d := KILKDRKD02Analyze(c); d.Status != "CONFLICT" || !d.Quarantine || len(d.Views) != 2 {
		t.Fatal(d)
	}
}
func TestKILKDRKD02NoProofAndStale(t *testing.T) {
	c := KILKDRKD02Fixture()
	c.Evidence = nil
	c.Reviewers = nil
	if d := KILKDRKD02Analyze(c); d.Status != "UNKNOWN" || !d.Quarantine {
		t.Fatal(d)
	}
	c = KILKDRKD02Fixture()
	for i := range c.SourceRoster {
		c.SourceRoster[i].Role = "MODEL"
		c.Evidence[i].Role = "MODEL"
	}
	c = KILKDRKD02Bind(c)
	for i := range c.Reviewers {
		c.Reviewers[i].ReviewOfSHA = KILKDRKD02EvidenceSetSHA(c.Evidence)
	}
	if d := KILKDRKD02Analyze(c); d.Status != "NEEDS_REVIEW" || !d.Quarantine {
		t.Fatal(d)
	}
	c = KILKDRKD02Fixture()
	c.Evidence[0].EvidenceSHA = KILKDRKD02Hash("corrected")
	if d := KILKDRKD02Analyze(c); d.Status != "NEEDS_REVIEW" || !d.Quarantine {
		t.Fatal(d)
	}
	c = KILKDRKD02Fixture()
	c.Reviewers[0].ReviewedAt = 19
	c.Reviewers[1].ReviewedAt = 19
	if d := KILKDRKD02Analyze(c); d.Status != "NEEDS_REVIEW" || !d.Quarantine {
		t.Fatal(d)
	}
}
func TestKILKDRKD02MalformedNoPartial(t *testing.T) {
	for _, f := range []func(*KILKDRKD02Case){
		func(c *KILKDRKD02Case) { c.Evidence[0].Claim = "" },
		func(c *KILKDRKD02Case) { c.Evidence[1].EvidenceID = c.Evidence[0].EvidenceID },
		func(c *KILKDRKD02Case) { c.Reviewers[1].EvidenceSHA = c.Reviewers[0].EvidenceSHA },
		func(c *KILKDRKD02Case) {
			c.Reviewers[0].EvidenceSHA = "0000000000000000000000000000000000000000000000000000000000000000"
		},
		func(c *KILKDRKD02Case) { c.Reviewers[0].Verdict = "fake" },
		func(c *KILKDRKD02Case) { c.Reviewers[0].AvailableAt = c.Reviewers[0].ReviewedAt - 1 },
		func(c *KILKDRKD02Case) { c.Cutoff++ },
	} {
		c := KILKDRKD02Fixture()
		f(&c)
		d := KILKDRKD02Analyze(c)
		if d.Status != "INVALID" || !d.Quarantine || len(d.Views) > 0 || d.SnapshotSHA != "" {
			t.Fatal(d)
		}
	}
}
func TestKILKDRKD02FutureAndBudget(t *testing.T) {
	c := KILKDRKD02Fixture()
	old := KILKDRKD02Analyze(c)
	late := c.Evidence[0]
	late.AvailableAt = c.Cutoff + 1
	late.Claim = ""
	late.EvidenceSHA = "garbage"
	r := c.Reviewers[0]
	r.AvailableAt = c.Cutoff + 1
	r.Verdict = "garbage"
	c.Evidence = append(c.Evidence, late)
	c.Reviewers = append(c.Reviewers, r)
	if d := KILKDRKD02Analyze(c); !reflect.DeepEqual(old, d) {
		t.Fatal(d)
	}
	c = KILKDRKD02Fixture()
	c.Evidence = make([]KILKDRKD02Evidence, KILKDRKD02MaxEvidence*2+1)
	if d := KILKDRKD02Analyze(c); d.Status != "INVALID" || !d.Quarantine {
		t.Fatal(d)
	}
	c = KILKDRKD02Fixture()
	c.ExpectedPlanSHA = ""
	if d := KILKDRKD02Analyze(c); d.Status != "UNKNOWN" || !d.Quarantine || d.ActualReleaseAllowed {
		t.Fatal(d)
	}
}
