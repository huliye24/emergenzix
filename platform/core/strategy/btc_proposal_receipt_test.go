package strategy

import (
	"testing"
)

func newReceipt(batch int, attempt string, outcome string, reject string) *LeagueProposalReceipt {
	return &LeagueProposalReceipt{
		BatchIndex:          batch,
		PromptDigest:        "prompt",
		ModelVersion:        "v1",
		TrainingInputDigest: "train",
		RawReplyDigest:      "reply",
		Seed:                12345,
		AttemptID:           attempt,
		Outcome:             outcome,
		RejectionReason:     reject,
	}
}

func TestLeagueProposalValidate(t *testing.T) {
	st := &LeagueProposalLedger{}
	// 1. Valid accepted receipt
	rec1 := newReceipt(1, "aid1", LeagueProposalOutcomeAccepted, "")
	if err := st.Validate(rec1); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	invalid, dup, timeout, accepted := st.Counts(1)
	if invalid != 0 || dup != 0 || timeout != 0 || accepted != 1 {
		t.Fatalf("counts after valid: %v %v %v %v", invalid, dup, timeout, accepted)
	}
	// 2. Duplicate attempt ID
	rec2 := newReceipt(1, "aid1", LeagueProposalOutcomeAccepted, "")
	if err := st.Validate(rec2); err == nil {
		t.Fatalf("expected duplicate error")
	}
	invalid, dup, timeout, accepted = st.Counts(1)
	if dup != 1 || accepted != 1 {
		t.Fatalf("counts after duplicate: invalid=%d dup=%d accepted=%d", invalid, dup, accepted)
	}
	// 3. Invalid missing PromptDigest
	rec3 := &LeagueProposalReceipt{
		BatchIndex:          1,
		PromptDigest:        "",
		ModelVersion:        "v1",
		TrainingInputDigest: "train",
		RawReplyDigest:      "reply",
		Seed:                0,
		AttemptID:           "aid2",
		Outcome:             LeagueProposalOutcomeAccepted,
	}
	if err := st.Validate(rec3); err == nil {
		t.Fatalf("expected invalid error for missing PromptDigest")
	}
	invalid, dup, timeout, accepted = st.Counts(1)
	if invalid != 1 {
		t.Fatalf("expected invalid count 1, got %d", invalid)
	}
	// 4. Rejected without reason
	rec4 := newReceipt(1, "aid3", LeagueProposalOutcomeRejected, "")
	if err := st.Validate(rec4); err == nil {
		t.Fatalf("expected error for rejected without reason")
	}
	invalid, dup, timeout, accepted = st.Counts(1)
	if invalid != 2 {
		t.Fatalf("expected invalid count 2, got %d", invalid)
	}
	// 5. Timeout receipt
	rec5 := newReceipt(1, "aid4", LeagueProposalOutcomeTimeout, "")
	if err := st.Validate(rec5); err != nil {
		t.Fatalf("unexpected error on timeout: %v", err)
	}
	invalid, dup, timeout, accepted = st.Counts(1)
	if timeout != 1 {
		t.Fatalf("expected timeout count 1, got %d", timeout)
	}
	// 6. Replay same receipt twice on new batch
	st2 := &LeagueProposalLedger{}
	rec6a := newReceipt(2, "aid5", LeagueProposalOutcomeAccepted, "")
	if err := st2.Validate(rec6a); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	rec6b := newReceipt(2, "aid5", LeagueProposalOutcomeAccepted, "")
	if err := st2.Validate(rec6b); err == nil {
		t.Fatalf("expected duplicate error on new batch")
	}
	invalid, dup, timeout, accepted = st2.Counts(2)
	if dup != 1 {
		t.Fatalf("expected duplicate count 1 in batch 2, got %d", dup)
	}
}
