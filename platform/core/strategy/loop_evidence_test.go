package strategy

import (
	"strings"
	"testing"
)

var loopTestHash = strings.Repeat("a", 64)
var loopTestPrice = strings.Repeat("b", 64)

// helper to create a valid RawEvidenceInput
func makeValidInput(stage Stage, run string) RawEvidenceInput {
	return RawEvidenceInput{
		Stage:            stage,
		RunID:            run,
		ArtifactPath:     "path/to/file.json",
		Hash:             loopTestHash,
		Symbol:           "BTC-USD",
		PriceCostVersion: loopTestPrice,
		FailureReason:    "",
	}
}

func TestNewLoopEvidence_Success(t *testing.T) {
	ex := []RawEvidenceInput{
		makeValidInput(StageGame, "run-g1"),
		makeValidInput(StageHistorical, "run-h1"),
		makeValidInput(StagePaper, "run-p1"),
	}
	le, err := NewLoopEvidence("candidate", 1, ex)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if le.ID != "candidate" || le.Version != 1 {
		t.Fatalf("unexpected meta: %+v", le)
	}
	if len(le.Evidence) != 3 {
		t.Fatalf("expected 3 evidence records, got %d", len(le.Evidence))
	}
}

func TestNewLoopEvidence_DuplicateRun(t *testing.T) {
	ex := []RawEvidenceInput{
		makeValidInput(StageGame, "dup-run"),
		makeValidInput(StageHistorical, "dup-run"),
	}
	if _, err := NewLoopEvidence("candidate", 1, ex); err == nil {
		t.Fatal("expected error for duplicate run_id")
	}
}

func TestNewLoopEvidence_InvalidHash(t *testing.T) {
	in := makeValidInput(StageGame, "run-g1")
	in.Hash = "short"
	if _, err := NewLoopEvidence("candidate", 1, []RawEvidenceInput{in}); err == nil {
		t.Fatal("expected error for invalid hash length")
	}
}

func TestNewLoopEvidence_MissingSymbol(t *testing.T) {
	in := makeValidInput(StageGame, "run-g1")
	in.Symbol = ""
	if _, err := NewLoopEvidence("candidate", 1, []RawEvidenceInput{in}); err == nil {
		t.Fatal("expected error for missing symbol")
	}
}

func TestNewLoopEvidence_Sealed(t *testing.T) {
	in := makeValidInput(StageGame, "run-g1")
	in.Sealed = true
	if _, err := NewLoopEvidence("candidate", 1, []RawEvidenceInput{in}); err == nil {
		t.Fatal("expected error for sealed evidence")
	}
}

func TestNewLoopEvidence_UnknownStage(t *testing.T) {
	in := makeValidInput(StageGame, "run-g1")
	in.Stage = "unknown"
	if _, err := NewLoopEvidence("candidate", 1, []RawEvidenceInput{in}); err == nil {
		t.Fatal("expected error for unknown stage")
	}
}

func TestNewLoopEvidence_FailureReasonMissing(t *testing.T) {
	in := RawEvidenceInput{
		Stage:            StageLiveReview,
		RunID:            "run-l1",
		ArtifactPath:     "path/to/file.json",
		Hash:             loopTestHash,
		Symbol:           "BTC-USD",
		PriceCostVersion: loopTestPrice,
	}
	if _, err := NewLoopEvidence("candidate", 1, []RawEvidenceInput{in}); err == nil {
		t.Fatal("expected error for missing failure reason on live review")
	}
}
