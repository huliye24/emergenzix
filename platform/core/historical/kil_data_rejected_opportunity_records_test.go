package historical

import "testing"

func TestKILDA15RejectedOpportunity(t *testing.T) {
	hyp := "profit: true"
	rec := NewKILDA15DecisionRecord(
		false,
		[]string{"SignalA"},
		[]KILDA15Reason{KILDA15ReasonNoSignal},
		"ABSTAIN",
		"v1.0.0",
		&hyp,
	)
	if !rec.IsRejected() {
		t.Fatalf("record should be rejected")
	}
	if rec.Eligibility != false {
		t.Fatalf("unexpected eligibility")
	}
	if rec.HypotheticalOutcome == nil || *rec.HypotheticalOutcome != hyp {
		t.Fatalf("unexpected hypothetical outcome")
	}
}

func TestKILDA15CounterfactualProfit(t *testing.T) {
	hyp := "profit: true"
	rec := NewKILDA15DecisionRecord(
		true,
		[]string{"SignalB"},
		[]KILDA15Reason{},
		"EXECUTE",
		"v1.0.0",
		&hyp,
	)
	if rec.IsRejected() {
		t.Fatalf("record should not be rejected")
	}
	if rec.Decision != "EXECUTE" {
		t.Fatalf("unexpected decision")
	}
}

func TestKILDA15MissingAllData(t *testing.T) {
	rec := NewKILDA15DecisionRecord(
		false,
		nil,
		nil,
		"ABSTAIN",
		"v1.0.0",
		nil,
	)
	if rec.Candidates != nil && len(rec.Candidates) != 0 {
		t.Fatalf("candidates should be empty")
	}
	if rec.RejectedReasons != nil && len(rec.RejectedReasons) != 0 {
		t.Fatalf("rejected reasons should be empty")
	}
}

func TestKILDA15SuppressedDuplicate(t *testing.T) {
	// same record twice should produce same ID and not duplicate structure
	rec1 := NewKILDA15DecisionRecord(
		true,
		[]string{"SignalC"},
		[]KILDA15Reason{},
		"ABSTAIN",
		"v1.0.0",
		nil,
	)
	rec2 := NewKILDA15DecisionRecord(
		true,
		[]string{"SignalC"},
		[]KILDA15Reason{},
		"ABSTAIN",
		"v1.0.0",
		nil,
	)
	if rec1.ID != rec2.ID {
		t.Fatalf("duplicate records should have same ID")
	}
}

func TestKILDA15NormalAbstention(t *testing.T) {
	rec := NewKILDA15DecisionRecord(
		true,
		[]string{"SignalD"},
		nil,
		"ABSTAIN",
		"v1.0.0",
		nil,
	)
	if rec.IsRejected() {
		t.Fatalf("record should be abstention, not rejected")
	}
}

func TestKILDA15NoMutation(t *testing.T) {
	seek := "abc"
	rec := NewKILDA15DecisionRecord(
		true,
		[]string{"SignalX"},
		[]KILDA15Reason{},
		"EXECUTE",
		"v1.0.0",
		&seek,
	)
	idBefore := rec.ID
	// mutate rec field, should not change ID
	rec.Decision = "ABSTAIN"
	if rec.ID != idBefore {
		t.Fatalf("ID should be immutable after creation")
	}
}
