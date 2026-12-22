package strategy

import "testing"

func TestKSLStatusView_LatestAndHelpers(t *testing.T) {
	l := NewLedger()
	// Add stages for a single candidate.
	stgSeq := []Stage{StageCandidate, StageGame, StageApprovedShadow, StageApprovedLive}
	for _, s := range stgSeq {
		rec := newSampleRecord("cand1", s)
		if err := l.AddRecord(rec); err != nil {
			t.Fatalf("failed to add record %s: %v", s, err)
		}
	}
	v := NewKSLStatusView(l)

	lr := v.LatestRecord("cand1")
	if lr == nil {
		t.Fatalf("expected latest record for cand1")
	}
	if lr.Stage != StageApprovedLive {
		t.Fatalf("expected StageApprovedLive, got %v", lr.Stage)
	}

	if h := v.EvidenceHashes("cand1"); len(h) == 0 {
		t.Fatalf("expected evidence hashes, got %+v", h)
	}

	if !v.Lease("cand1") {
		t.Fatalf("expected lease true for approved live")
	}

	if v.Pending("cand1") {
		t.Fatalf("expected pending false for live record")
	}

	if b := v.Budget("cand1"); b != "TEST" {
		t.Fatalf("expected budget symbol TEST, got %s", b)
	}

	if errStr := v.RecentError("cand1"); errStr != "" {
		t.Fatalf("expected empty recent error, got %s", errStr)
	}
}

func TestKSLStatusView_UnknownID(t *testing.T) {
	l := NewLedger()
	v := NewKSLStatusView(l)
	if lr := v.LatestRecord("unknown"); lr != nil {
		t.Fatalf("expected nil for unknown id, got %+v", lr)
	}
	if h := v.EvidenceHashes("unknown"); h != nil {
		t.Fatalf("expected nil evidence for unknown id")
	}
}

func TestKSLStatusView_RecordsOrdering(t *testing.T) {
	l := NewLedger()
	// Add records out of order
	rec1 := newSampleRecord("cand2", StageCandidate)      // Stage 1
	rec2 := newSampleRecord("cand2", StageGame)           // Stage 2
	rec3 := newSampleRecord("cand2", StageApprovedShadow) // Stage 6
	rec4 := newSampleRecord("cand2", StageApprovedLive)   // Stage 7
	for _, r := range []*Record{rec1, rec2, rec3, rec4} {
		if err := l.AddRecord(r); err != nil {
			t.Fatalf("add error: %v", err)
		}
	}
	v := NewKSLStatusView(l)
	all := v.RecordsForID("cand2")
	if len(all) != 4 {
		t.Fatalf("expected 4 records, got %d", len(all))
	}
	if all[0].Stage != StageCandidate || all[1].Stage != StageGame || all[2].Stage != StageApprovedShadow || all[3].Stage != StageApprovedLive {
		t.Fatalf("records not sorted by stage: %+v", all)
	}
}
