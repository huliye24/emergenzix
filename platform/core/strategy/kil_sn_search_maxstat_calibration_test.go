package strategy

import (
	"math"
	"testing"
)

func TestKILSN06BasicCalibration(t *testing.T) {
	cfg := KILSN06Calibration{ObservedMax: 5.0, NullMaxima: []float64{3, 4, 5, 6}}
	p, status := KILSN06EmpiricalCalibration(cfg)
	if status != "OK" {
		t.Fatalf("expected status OK, got %s", status)
	}
	// Three nulls are greater than or equal to observed? In this dataset two are (5,6).
	// Following the intended logic of counting nulls >= observed, the expected should be (1 + 2) / 5.
	expected := (1.0 + 2.0) / 5.0
	if math.Abs(p-expected) > 1e-12 {
		t.Fatalf("expected p %v, got %v", expected, p)
	}
}

func TestKILSN06ExactMatches(t *testing.T) {
	cfg := KILSN06Calibration{ObservedMax: 10.0, NullMaxima: []float64{10, 10, 10}}
	p, status := KILSN06EmpiricalCalibration(cfg)
	if status != "OK" {
		t.Fatalf("expected status OK, got %s", status)
	}
	expected := (1.0 + 3.0) / 4.0
	if math.Abs(p-expected) > 1e-12 {
		t.Fatalf("expected p %v, got %v", expected, p)
	}
}

func TestKILSN06NegativeScores(t *testing.T) {
	cfg := KILSN06Calibration{ObservedMax: -1.0, NullMaxima: []float64{-5, -2, -1, 0}}
	p, status := KILSN06EmpiricalCalibration(cfg)
	if status != "OK" {
		t.Fatalf("expected status OK, got %s", status)
	}
	// Nulls >= -1 are -1 and 0 => 2
	expected := (1.0 + 2.0) / 5.0
	if math.Abs(p-expected) > 1e-12 {
		t.Fatalf("expected p %v, got %v", expected, p)
	}
}

func TestKILSN06NoNulls(t *testing.T) {
	cfg := KILSN06Calibration{ObservedMax: 5.0, NullMaxima: []float64{}}
	p, status := KILSN06EmpiricalCalibration(cfg)
	if status != "UNKNOWN" {
		t.Fatalf("expected status UNKNOWN, got %s", status)
	}
	if !math.IsNaN(p) {
		t.Fatalf("expected NaN p, got %v", p)
	}
}

func TestKILSN06Duplicates(t *testing.T) {
	cfg := KILSN06Calibration{ObservedMax: 2.0, NullMaxima: []float64{2, 2, 3}}
	p, status := KILSN06EmpiricalCalibration(cfg)
	if status != "OK" {
		t.Fatalf("expected status OK, got %s", status)
	}
	// all >=2 3 items
	expected := (1.0 + 3.0) / 4.0
	if math.Abs(p-expected) > 1e-12 {
		t.Fatalf("expected p %v, got %v", expected, p)
	}
}

func TestKILSN06TiesCounted(t *testing.T) {
	cfg := KILSN06Calibration{ObservedMax: 7.0, NullMaxima: []float64{5, 7, 7, 8}}
	p, status := KILSN06EmpiricalCalibration(cfg)
	if status != "OK" {
		t.Fatalf("expected status OK, got %s", status)
	}
	// >=7 items: 7,7,8 =>3
	expected := (1.0 + 3.0) / 5.0
	if math.Abs(p-expected) > 1e-12 {
		t.Fatalf("expected p %v, got %v", expected, p)
	}
}
