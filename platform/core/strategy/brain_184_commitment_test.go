package strategy

import (
	"testing"
)

func TestBrain184Commitment_Satisfied(t *testing.T) {
	c := NewBrain184C1Commitment("expected outcome")
	if !c.IsSatisfied("expected outcome") {
		t.Fatalf("commitment should be satisfied when actual matches expectation")
	}
}

func TestBrain184Commitment_Rejection(t *testing.T) {
	c := NewBrain184C1Commitment("expected outcome")
	if c.IsSatisfied("unexpected outcome") {
		t.Fatalf("commitment should be rejected when actual does not match expectation")
	}
}

func TestBrain184Commitment_Isolation(t *testing.T) {
	original := "original"
	c := NewBrain184C1Commitment(original)
	original = "changed"
	if c.Expected() != "original" {
		t.Fatalf("commitment should retain original expectation; got %q", c.Expected())
	}
}
