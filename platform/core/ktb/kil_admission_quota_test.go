package ktb

import (
	"testing"
	"time"
)

func baseProposal(id, module, family string, confirmed bool, utc time.Time) Proposal {
	return Proposal{ID: id, Module: module, Family: family, Confirmed: confirmed, UTCTime: utc}
}

func TestAdmitDailyModuleLimits(t *testing.T) {
	q := KILAdmissionQuota{DailyLimit: 3, ModuleLimit: 1}

	day := time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)
	proposals := []Proposal{
		baseProposal("p1", "A", "F1", true, day),
		baseProposal("p2", "A", "F2", false, day.Add(1*time.Hour)),
		baseProposal("p3", "B", "F1", true, day.Add(2*time.Hour)),
		baseProposal("p4", "B", "F2", false, day.Add(3*time.Hour)),
		baseProposal("p5", "C", "F1", true, day.Add(4*time.Hour)),
	}

	accepted := q.Admit(proposals)

	if len(accepted) != 3 {
		// Expect only three accepted due to daily limit.
		t.Fatalf("expected 3 accepted, got %d", len(accepted))
	}

	// Check that only one per module is accepted.
	moduleCounts := make(map[string]int)
	for _, p := range accepted {
		moduleCounts[p.Module]++
	}
	for mod, cnt := range moduleCounts {
		if cnt != 1 {
			t.Fatalf("module %s has %d accepted, expected 1", mod, cnt)
		}
	}

	// Ensure that accepted proposals are the earliest ones respecting limits.
	if accepted[0].ID != "p1" || accepted[1].ID != "p3" || accepted[2].ID != "p5" {
		t.Fatalf("unexpected accepted order: %v", accepted)
	}
}

func TestAdmitCrossDayReset(t *testing.T) {
	q := KILAdmissionQuota{DailyLimit: 3, ModuleLimit: 1}

	t1 := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	t2 := t1.Add(24 * time.Hour) // next day
	proposals := []Proposal{
		baseProposal("p1", "A", "F1", true, t1),
		baseProposal("p2", "B", "F2", true, t1.Add(1*time.Hour)),
		baseProposal("p3", "C", "F3", true, t1.Add(2*time.Hour)),
		baseProposal("p4", "A", "F4", true, t2),
		baseProposal("p5", "A", "F5", true, t2.Add(1*time.Hour)),
	}

	accepted := q.Admit(proposals)

	if len(accepted) != 4 {
		t.Fatalf("expected 4 accepted, got %d", len(accepted))
	}

	// Count per day
	dayCounts := make(map[string]int)
	for _, p := range accepted {
		dayCounts[p.UTCTime.UTC().Format("2006-01-02")]++
	}
	if dayCounts["2026-12-20"] != 3 || dayCounts["2026-12-21"] != 1 {
		t.Fatalf("unexpected day counts: %v", dayCounts)
	}
}

func TestAdmitUnconfirmedCount(t *testing.T) {
	q := KILAdmissionQuota{DailyLimit: 2, ModuleLimit: 2}

	day := time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)
	proposals := []Proposal{
		baseProposal("p1", "A", "F1", false, day), // unconfirmed counts
		baseProposal("p2", "A", "F2", false, day.Add(1*time.Hour)),
		baseProposal("p3", "B", "F1", true, day.Add(2*time.Hour)),
	}

	accepted := q.Admit(proposals)

	// Only first two should be accepted because daily limit 2.
	if len(accepted) != 2 || accepted[0].ID != "p1" || accepted[1].ID != "p2" {
		t.Fatalf("unexpected accepted: %v", accepted)
	}
}
