package strategy

import "testing"

func KILNE12kilne12Cand(id, genome, behavior string) KILNE12Candidate {
	return KILNE12Candidate{ID: id, Generation: 1, GenomeHash: genome, BehaviorSignature: behavior,
		DescriptorSchema: "desc/v1", BehaviorFixture: "fixture/v1", Observations: 10, EvidenceKnown: true}
}

func TestKILNE12DifferentGenomeSameBehavior(t *testing.T) {
	cands := []KILNE12Candidate{KILNE12kilne12Cand("a", "g1", "sig1"), KILNE12kilne12Cand("b", "g2", "sig1")}
	res, err := KILNE12Audit(cands, KILNE12Thresholds{CollapseConcentration: 0.8, MinCandidates: 2})
	if err != nil {
		t.Fatal(err)
	}
	if res.DistinctSignatures != 1 || res.CloneGroups != 1 || !res.Collapsed || res.Status != KILNE12StatusCollapse {
		t.Fatalf("same behavior not detected: %+v", res)
	}
}

func TestKILNE12DiverseVsAllIdenticalAndReplay(t *testing.T) {
	div := []KILNE12Candidate{KILNE12kilne12Cand("a", "g1", "s1"), KILNE12kilne12Cand("b", "g2", "s2"), KILNE12kilne12Cand("c", "g3", "s3")}
	th := KILNE12Thresholds{CollapseConcentration: 0.8, MinCandidates: 3}
	r1, err := KILNE12Audit(div, th)
	if err != nil || r1.Collapsed || r1.DistinctSignatures != 3 || r1.CloneGroups != 0 {
		t.Fatalf("diverse wrong: %+v err=%v", r1, err)
	}
	r2, _ := KILNE12Audit(div, th)
	if r1.Status != r2.Status || r1.Concentration != r2.Concentration || len(r1.Groups) != len(r2.Groups) {
		t.Fatal("replay not deterministic")
	}
	all := []KILNE12Candidate{KILNE12kilne12Cand("a", "g1", "same"), KILNE12kilne12Cand("b", "g2", "same"), KILNE12kilne12Cand("c", "g3", "same")}
	r3, _ := KILNE12Audit(all, th)
	if !r3.Collapsed || r3.CloneGroups != 1 || r3.DistinctSignatures != 1 {
		t.Fatalf("all-identical wrong: %+v", r3)
	}
}

func TestKILNE12MissingAndScopeDrift(t *testing.T) {
	cands := []KILNE12Candidate{KILNE12kilne12Cand("a", "g1", "s1"), KILNE12kilne12Cand("b", "g2", "s2")}
	cands[1].EvidenceKnown = false
	res, err := KILNE12Audit(cands, KILNE12Thresholds{CollapseConcentration: 0.8, MinCandidates: 2})
	if err != nil || res.Status != KILNE12StatusUnknown || res.Missing != 1 || res.Collapsed {
		t.Fatalf("missing evidence must be UNKNOWN: %+v err=%v", res, err)
	}
	cands[1].EvidenceKnown = true
	cands[1].DescriptorSchema = "desc/v2"
	if _, err := KILNE12Audit(cands, KILNE12Thresholds{CollapseConcentration: 0.8, MinCandidates: 2}); err == nil {
		t.Fatal("scope drift must reject")
	}
	dup := []KILNE12Candidate{KILNE12kilne12Cand("a", "g1", "s1"), KILNE12kilne12Cand("a", "g2", "s2")}
	if _, err := KILNE12Audit(dup, KILNE12Thresholds{CollapseConcentration: 0.8, MinCandidates: 2}); err == nil {
		t.Fatal("duplicate IDs must reject")
	}
}
