package strategy

import (
	"testing"
)

func TestKILRL14GoldenEpisode(t *testing.T) {
	ep := KILRL14NewEpisode(10)
	if err := ep.AddToken(KILRL14Token("A")); err != nil {
		t.Fatalf("unexpected error adding token A: %v", err)
	}
	if err := ep.AddToken(KILRL14Token("B")); err != nil {
		t.Fatalf("unexpected error adding token B: %v", err)
	}
	if err := ep.AddToken(KILRL14TokenSEP); err != nil {
		t.Fatalf("unexpected error adding SEP: %v", err)
	}
	if err := ep.AddToken(KILRL14TokenEND); err != nil {
		t.Fatalf("unexpected error adding END: %v", err)
	}
	if !ep.Finished() {
		t.Fatalf("episode not marked finished after END")
	}
	if got := ep.Score(); got != 1.0 {
		t.Fatalf("expected score 1.0 got %f", got)
	}
}

func TestKILRL14IllegalToken(t *testing.T) {
	ep := KILRL14NewEpisode(5)
	if err := ep.AddToken(KILRL14Token("BAD")); err == nil {
		t.Fatal("expected error for illegal token")
	}
}

func TestKILRL14Overbudget(t *testing.T) {
	ep := KILRL14NewEpisode(2)
	if err := ep.AddToken(KILRL14Token("A")); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := ep.AddToken(KILRL14Token("B")); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := ep.AddToken(KILRL14Token("C")); err == nil {
		t.Fatal("expected overbudget error")
	}
}

func TestKILRL14DuplicateBeginning(t *testing.T) {
	ep := KILRL14NewEpisode(5)
	if err := ep.AddToken(KILRL14TokenBegin); err == nil {
		t.Fatal("expected error when adding BEGIN after start")
	}
}

func TestKILRL14FinishWithoutEnd(t *testing.T) {
	ep := KILRL14NewEpisode(5)
	if err := ep.AddToken(KILRL14Token("A")); err != nil {
		t.Fatalf("unexpected error")
	}
	if ep.Finished() {
		t.Fatal("episode finished prematurely")
	}
	if got := ep.Score(); got != 0.0 {
		t.Fatalf("expected 0.0 score before END, got %f", got)
	}
}

func TestKILRL14AddAfterFinish(t *testing.T) {
	ep := KILRL14NewEpisode(5)
	if err := ep.AddToken(KILRL14Token("A")); err != nil {
		t.Fatalf("unexpected error")
	}
	if err := ep.AddToken(KILRL14TokenEND); err != nil {
		t.Fatalf("unexpected error")
	}
	if err := ep.AddToken(KILRL14Token("B")); err == nil {
		t.Fatal("expected error adding token after finished")
	}
}
