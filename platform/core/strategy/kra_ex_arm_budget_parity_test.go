package strategy

import (
	"math"
	"strings"
	"testing"
)

func baseMeta() ArmMetadata {
	return ArmMetadata{
		World:          "world-001",
		Cohort:         "cohort-A",
		InitialCapital: 100000.0,
		Currency:       "USD",
		FixedNotional:  50000.0,
		RiskBudget:     20000.0,
		Leverage:       2.0,
		MarginMode:     "isolated",
	}
}

func TestParityCheck_Identical(t *testing.T) {
	lhs := baseMeta()
	rhs := baseMeta()
	if err := ParityCheck(lhs, rhs); err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
}

func TestParityCheck_WorldMismatch(t *testing.T) {
	lhs := baseMeta()
	rhs := baseMeta()
	rhs.World = "world-002"
	if err := ParityCheck(lhs, rhs); err == nil || !strings.Contains(err.Error(), "world mismatch") {
		t.Fatalf("expected world mismatch error, got %v", err)
	}
}

func TestParityCheck_CurrencyMismatch(t *testing.T) {
	lhs := baseMeta()
	rhs := baseMeta()
	rhs.Currency = "EUR"
	if err := ParityCheck(lhs, rhs); err == nil || !strings.Contains(err.Error(), "currency mismatch") {
		t.Fatalf("expected currency mismatch error, got %v", err)
	}
}

func TestParityCheck_NegativeCapital(t *testing.T) {
	lhs := baseMeta()
	rhs := baseMeta()
	lhs.InitialCapital = -5000
	if err := ParityCheck(lhs, rhs); err == nil || !strings.Contains(err.Error(), "negative InitialCapital") {
		t.Fatalf("expected negative capital error, got %v", err)
	}
}

func TestParityCheck_NonFinite(t *testing.T) {
	lhs := baseMeta()
	rhs := baseMeta()
	lhs.FixedNotional = math.NaN()
	if err := ParityCheck(lhs, rhs); err == nil || !strings.Contains(err.Error(), "invalid numeric value for FixedNotional") {
		t.Fatalf("expected invalid numeric value error, got %v", err)
	}
}
