package strategy

import "testing"

func baseProposal() *GameMasterProposal {
	return &GameMasterProposal{
		ID: "p1", BaseRevision: 1, CurrentRevision: 1,
		EvidenceIDs: []string{"train-1"}, RosterDiff: []string{"add challenger"},
		Thesis: "regime-conditional edge", Falsifier: "no gain in held-out TRAIN",
		ChangeMask: []string{"roster"}, Budget: 10,
		OwnerApproved: false,
	}
}

func TestGameMasterProposalValid(t *testing.T) {
	p := baseProposal()
	if err := p.Validate(); err != nil {
		t.Fatal(err)
	}
	d1, err := p.Digest()
	if err != nil || len(d1) != 64 {
		t.Fatalf("bad digest: %q %v", d1, err)
	}
	p2 := *p
	p2.Thesis = "changed"
	d2, _ := p2.Digest()
	if d2 == d1 {
		t.Fatal("digest must change with content")
	}
}

func TestGameMasterProposalRejectsUnsafeAndIncomplete(t *testing.T) {
	cases := []func(*GameMasterProposal){
		func(p *GameMasterProposal) { p.EvidenceIDs = nil },
		func(p *GameMasterProposal) { p.BaseRevision = 2; p.CurrentRevision = 1 },
		func(p *GameMasterProposal) { p.RosterDiff = nil; p.PolicyDiff = nil },
		func(p *GameMasterProposal) { p.SealedSource = true },
		func(p *GameMasterProposal) { p.LiveOrAccountSource = true },
		func(p *GameMasterProposal) { p.PrivateRivalSource = true },
		func(p *GameMasterProposal) { p.ModelCallOnDecisionPath = true },
		func(p *GameMasterProposal) { p.LiveEligible = true; p.OwnerApproved = false },
		func(p *GameMasterProposal) { p.Falsifier = "" },
		func(p *GameMasterProposal) { p.Budget = 0 },
	}
	for i, mutate := range cases {
		p := baseProposal()
		mutate(p)
		if err := p.Validate(); err == nil {
			t.Fatalf("case %d should be rejected", i)
		}
	}
}
