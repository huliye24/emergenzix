package strategy

import "testing"

func kilrl22Receipt() KILRL22Receipt {
	return KILRL22Receipt{BatchID: "b1", CandidateHash: "c1", BehaviorHash: "beh1", Epoch: 1,
		KL: 0.01, GradNorm: 0.5, LossBefore: 1.0, LossAfter: 0.8, StepsUsed: 2,
		LastValidCheckpoint: "ckpt1", DiagnosticsComplete: true, MetricsValid: true}
}

func kilrl22Thresholds() KILRL22Thresholds {
	return KILRL22Thresholds{MaxKL: 0.05, MaxGradNorm: 1, MaxEpoch: 5, MaxStepBudget: 10, AllowPromotion: true}
}

func TestKILRL22ThresholdEqualityAndPromotion(t *testing.T) {
	r := kilrl22Receipt()
	r.KL = 0.05 // equality is within the declared limit
	d := KILRL22Evaluate(r, kilrl22Thresholds())
	if d.Status != KILRL22StatusOK || !d.Promote || d.Checkpoint != "ckpt1" {
		t.Fatalf("unexpected decision: %+v", d)
	}
}

func TestKILRL22StopRejectAndLossConvention(t *testing.T) {
	r := kilrl22Receipt()
	r.KL = 0.2
	d := KILRL22Evaluate(r, kilrl22Thresholds())
	if !d.Stop || d.Promote || d.Checkpoint != "ckpt1" {
		t.Fatalf("high KL must stop and retain checkpoint: %+v", d)
	}
	r = kilrl22Receipt()
	r.LossAfter = r.LossBefore + 0.1
	d = KILRL22Evaluate(r, kilrl22Thresholds())
	if !d.Reject || d.Promote {
		t.Fatalf("loss increase must reject promotion: %+v", d)
	}
}

func TestKILRL22MissingStaleDuplicateAndRecovery(t *testing.T) {
	r := kilrl22Receipt()
	r.DiagnosticsComplete = false
	if d := KILRL22Evaluate(r, kilrl22Thresholds()); d.Status != KILRL22StatusUnknown || d.Promote {
		t.Fatalf("missing diagnostics must be UNKNOWN: %+v", d)
	}
	r = kilrl22Receipt()
	r.StaleReceipt = true
	if d := KILRL22Evaluate(r, kilrl22Thresholds()); d.Status != KILRL22StatusUnknown {
		t.Fatalf("stale receipt must be UNKNOWN: %+v", d)
	}
	r = kilrl22Receipt()
	r.DuplicateReceipt = true
	if d := KILRL22Evaluate(r, kilrl22Thresholds()); d.Status != KILRL22StatusUnknown {
		t.Fatalf("duplicate receipt must be UNKNOWN: %+v", d)
	}
	r = kilrl22Receipt()
	r.KL = 0.2
	d := KILRL22Evaluate(r, kilrl22Thresholds())
	if d.Checkpoint != "ckpt1" {
		t.Fatalf("recovery checkpoint must be last valid: %+v", d)
	}
	r = kilrl22Receipt()
	r.KL = 0.01
	r.KL = 0.05
	if d := KILRL22Evaluate(r, KILRL22Thresholds{MaxKL: 0.05, MaxGradNorm: 1, AllowPromotion: false}); d.Status != KILRL22StatusReject || d.Promote {
		t.Fatalf("unapproved promotion must reject: %+v", d)
	}
}
