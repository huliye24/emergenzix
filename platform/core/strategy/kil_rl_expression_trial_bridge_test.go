package strategy

import "testing"

func TestKILRL13NewTrialBridgeDeterministic(t *testing.T) {
	expr := "let x = 42;"
	baseline := "baseline-v1"
	r1, err := KILRL13NewTrialBridge(expr, baseline, "cmp", 1, 10.0, "metric", 100.0, "phase")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	r2, err := KILRL13NewTrialBridge(expr, baseline, "cmp", 1, 10.0, "metric", 100.0, "phase")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r1.ExprDigest != r2.ExprDigest {
		t.Errorf("expected same expr digest, got %s vs %s", r1.ExprDigest, r2.ExprDigest)
	}
	if r1.BaselineHash != r2.BaselineHash {
		t.Errorf("expected same baseline hash, got %s vs %s", r1.BaselineHash, r2.BaselineHash)
	}
}

func TestKILRL13DifferentBaselineProducesDifferentHash(t *testing.T) {
	expr := "let x = 42;"
	r1, err := KILRL13NewTrialBridge(expr, "baseline-1", "cmp", 1, 10.0, "metric", 100.0, "phase")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	r2, err := KILRL13NewTrialBridge(expr, "baseline-2", "cmp", 1, 10.0, "metric", 100.0, "phase")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r1.BaselineHash == r2.BaselineHash {
		t.Errorf("expected different baseline hashes, got %s", r1.BaselineHash)
	}
}

func TestKILRL13MissingBaselineError(t *testing.T) {
	_, err := KILRL13NewTrialBridge("expr", "", "cmp", 0, 0, "", 0, "")
	if err == nil {
		t.Fatalf("expected error for missing baseline, got nil")
	}
}

func TestKILRL13MissingExpressionError(t *testing.T) {
	_, err := KILRL13NewTrialBridge("", "baseline", "cmp", 0, 0, "", 0, "")
	if err == nil {
		t.Fatalf("expected error for missing expression, got nil")
	}
}
