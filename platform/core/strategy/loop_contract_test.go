package strategy

import (
	"testing"
	"time"
)

const dummyHash = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"

func TestNewLoopContractValid(t *testing.T) {
	lc, err := NewLoopContract("cand1", 1, StageGame, []string{"parent1"}, []string{"evid1"}, time.Now(), dummyHash, "exp1", "rev1", StageGame, ResultSuccess, "")
	if err != nil {
		t.Fatalf("expected success, got %v", err)
	}
	if lc.CandidateID != "cand1" {
		t.Fatalf("candidate id mismatch %q", lc.CandidateID)
	}
}

func TestNewLoopContractMissingID(t *testing.T) {
	_, err := NewLoopContract("", 1, StageGame, nil, nil, time.Now(), dummyHash, "exp1", "rev1", StageGame, ResultSuccess, "")
	if err == nil {
		t.Fatal("expected error for missing candidate id")
	}
}

func TestNewLoopContractDuplicateEvidence(t *testing.T) {
	_, err := NewLoopContract("cand1", 1, StageGame, nil, []string{"evid1", "evid1"}, time.Now(), dummyHash, "exp1", "rev1", StageGame, ResultSuccess, "")
	if err == nil {
		t.Fatal("expected error for duplicate evidence ids")
	}
}

func TestNewLoopContractInvalidStage(t *testing.T) {
	_, err := NewLoopContract("cand1", 1, Stage(Stage("unknown")), nil, nil, time.Now(), dummyHash, "exp1", "rev1", StageGame, ResultSuccess, "")
	if err == nil {
		t.Fatal("expected error for invalid stage")
	}
}

func TestNewLoopContractFailureWithoutReason(t *testing.T) {
	_, err := NewLoopContract("cand1", 1, StageGame, nil, nil, time.Now(), dummyHash, "exp1", "rev1", StageGame, ResultFailure, "")
	if err == nil {
		t.Fatal("expected error for failure without reason")
	}
}

func TestNewLoopContractReasonWithSuccess(t *testing.T) {
	_, err := NewLoopContract("cand1", 1, StageGame, nil, nil, time.Now(), dummyHash, "exp1", "rev1", StageGame, ResultSuccess, "unexpected")
	if err == nil {
		t.Fatal("expected error for success with failure reason")
	}
}

func TestNewLoopContractHashLength(t *testing.T) {
	badHash := "short"
	_, err := NewLoopContract("cand1", 1, StageGame, nil, nil, time.Now(), badHash, "exp1", "rev1", StageGame, ResultSuccess, "")
	if err == nil {
		t.Fatal("expected error for invalid hash length")
	}
}
