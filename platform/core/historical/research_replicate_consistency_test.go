package historical

import (
	"math"
	"testing"
)

func TestT900x216Audit_basic(t *testing.T) {
	reps := []T900x216Replicate{
		{ID: "1", Identity: "exp", Digest: "A", Metrics: map[string]float64{"m": 1.0}, Config: "c1", Seed: 42, Success: true},
		{ID: "2", Identity: "exp", Digest: "A", Metrics: map[string]float64{"m": 1.0}, Config: "c1", Seed: 42, Success: true},
	}
	tol := map[string]T900x216Tolerance{"m": {Abs: 0, Rel: 0}}
	s := T900x216Audit(reps, tol)
	if s.ExactDigest != 1 || s.ExactMetrics != 1 {
		t.Errorf("expected exact digest and metrics count 1, got %+v", s)
	}
}

func TestT900x216Audit_approximate(t *testing.T) {
	reps := []T900x216Replicate{
		{ID: "1", Identity: "exp", Digest: "A", Metrics: map[string]float64{"m": 1.0}, Config: "c1", Seed: 42, Success: true},
		{ID: "2", Identity: "exp", Digest: "B", Metrics: map[string]float64{"m": 1.0000001}, Config: "c1", Seed: 42, Success: true},
	}
	tol := map[string]T900x216Tolerance{"m": {Abs: 2e-7, Rel: 2e-7}}
	s := T900x216Audit(reps, tol)
	if s.WithinTolerance != 1 || s.ExactDigest != 0 || s.ExactMetrics != 0 {
		t.Errorf("expected one within tolerance, got %+v", s)
	}
}

func TestT900x216Audit_conflict(t *testing.T) {
	reps := []T900x216Replicate{
		{ID: "1", Identity: "exp", Digest: "A", Metrics: map[string]float64{"m": 1.0}, Config: "c1", Seed: 42, Success: true},
		{ID: "3", Identity: "exp", Digest: "B", Metrics: map[string]float64{"m": 1.0}, Config: "c1", Seed: 42, Success: true},
	}
	tol := map[string]T900x216Tolerance{"m": {Abs: 0, Rel: 0}}
	s := T900x216Audit(reps, tol)
	if s.Conflict != 1 {
		t.Errorf("expected conflict, got %+v", s)
	}
}

func TestT900x216Audit_missing(t *testing.T) {
	reps := []T900x216Replicate{
		{ID: "1", Identity: "exp", Digest: "A", Metrics: map[string]float64{"m": 1.0}, Config: "c1", Seed: 42, Success: true},
		{ID: "4", Identity: "exp", Digest: "A", Metrics: map[string]float64{"m": 1.0}, Config: "c1", Seed: 42, Success: false},
	}
	tol := map[string]T900x216Tolerance{"m": {Abs: 0, Rel: 0}}
	s := T900x216Audit(reps, tol)
	if s.MissingOrFailed != 1 {
		t.Errorf("expected 1 missing/failed, got %+v", s)
	}
}

func TestT900x216Audit_incomparable(t *testing.T) {
	reps := []T900x216Replicate{
		{ID: "1", Identity: "exp", Digest: "A", Metrics: map[string]float64{"m": 1.0}, Config: "c1", Seed: 42, Success: true},
		{ID: "5", Identity: "exp", Digest: "A", Metrics: map[string]float64{"m": 1.0}, Config: "c2", Seed: 42, Success: true},
	}
	tol := map[string]T900x216Tolerance{"m": {Abs: 0, Rel: 0}}
	s := T900x216Audit(reps, tol)
	if s.Incomparable != 1 {
		t.Errorf("expected 1 incomparable, got %+v", s)
	}
}

func TestT900x216Audit_invalid_tol(t *testing.T) {
	reps := []T900x216Replicate{
		{ID: "1", Identity: "exp", Digest: "A", Metrics: map[string]float64{"m": 1.0}, Config: "c1", Seed: 42, Success: true},
	}
	tol := map[string]T900x216Tolerance{"m": {Abs: math.Inf(1), Rel: 0}}
	s := T900x216Audit(reps, tol)
	if s.InvalidTolerance != 1 {
		t.Errorf("expected 1 invalid tolerance, got %+v", s)
	}
}
