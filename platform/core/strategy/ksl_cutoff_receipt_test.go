package strategy

import (
	"testing"
	"time"
)

func TestKSLCutoffReceipt(t *testing.T) {
	cutoff := time.Unix(100, 0)
	kr := NewKSLCutoffReceipt(cutoff)

	// valid record before cutoff
	ts1 := time.Unix(50, 0)
	if err := kr.AddReceipt("rec1", ts1, "pending"); err != nil {
		t.Fatalf("expected success, got %v", err)
	}

	// duplicate identical record – should succeed quietly
	if err := kr.AddReceipt("rec1", ts1, "pending"); err != nil {
		t.Fatalf("duplicate identical should not error, got %v", err)
	}

	// rewrite attempt with different decision – error
	if err := kr.AddReceipt("rec1", ts1, "accepted"); err == nil {
		t.Fatalf("expected rewrite error, got nil")
	}

	// late receipt after cutoff – error
	if err := kr.AddReceipt("rec2", time.Unix(150, 0), "pending"); err == nil {
		t.Fatalf("expected late receipt error, got nil")
	}

	// missing id
	if err := kr.AddReceipt("", ts1, "pending"); err == nil {
		t.Fatalf("expected missing id error, got nil")
	}

	// Get should return stored record
	ts, dec, ok := kr.Get("rec1")
	if !ok || !ts.Equal(ts1) || dec != "pending" {
		t.Fatalf("expected record for rec1, got ts=%v dec=%s ok=%v", ts, dec, ok)
	}
}
