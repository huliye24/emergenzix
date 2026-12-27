package historical

import "testing"

func TestKILDA20Transfer_Evaluate_Positive(t *testing.T) {
	rec := NewKILDA20TransferRecord("BTC", "ETH", "1d", "open", "unit", 10, 20, 5, false)
	pos, neg, inc := rec.Evaluate()
	if !pos || neg || inc {
		t.Fatalf("expected positive, got pos=%v neg=%v inc=%v", pos, neg, inc)
	}
}

func TestKILDA20Transfer_Evaluate_Negative(t *testing.T) {
	rec := NewKILDA20TransferRecord("BTC", "ETH", "1d", "open", "unit", 20, 10, 5, false)
	pos, neg, inc := rec.Evaluate()
	if pos || !neg || inc {
		t.Fatalf("expected negative, got pos=%v neg=%v inc=%v", pos, neg, inc)
	}
}

func TestKILDA20Transfer_Evaluate_InconclusiveLowSupport(t *testing.T) {
	rec := NewKILDA20TransferRecord("BTC", "ETH", "1d", "open", "unit", 10, 10, 1, false)
	pos, neg, inc := rec.Evaluate()
	if pos || neg || !inc {
		t.Fatalf("expected inconclusive, got pos=%v neg=%v inc=%v", pos, neg, inc)
	}
}

func TestKILDA20Transfer_Evaluate_InvalidMissingTarget(t *testing.T) {
	rec := NewKILDA20TransferRecord("BTC", "", "1d", "open", "unit", 10, 20, 5, false)
	if rec.Valid {
		t.Fatalf("record should be invalid when target missing")
	}
}

func TestKILDA20Transfer_Evaluate_OppositeSignBTCETH(t *testing.T) {
	// In this synthetic case, earlier state had pre cost 20, post 10 => negative transfer
	rec := NewKILDA20TransferRecord("BTC", "ETH", "1d", "open", "unit", 20, 10, 5, false)
	pos, neg, inc := rec.Evaluate()
	if pos || !neg || inc {
		t.Fatalf("expected negative for BTC->ETH opposite sign, got pos=%v neg=%v inc=%v", pos, neg, inc)
	}
}
