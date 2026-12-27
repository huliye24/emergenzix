package historical

import (
	"context"
	"math/rand"
	"testing"
	"time"
)

// kildnedn17NegativeStrategy wraps a mock strategy and negates amount values.
// It implements the Strategy interface.
type kildnedn17NegativeStrategy struct{ *KILDNEDN17MockStrategy }

func (s *kildnedn17NegativeStrategy) Run(ctx context.Context, bars []Bar, rnd *rand.Rand) ([]Decision, error) {
	decisions, err := s.KILDNEDN17MockStrategy.Run(ctx, bars, rnd)
	if err != nil {
		return nil, err
	}
	for i := range decisions {
		decisions[i].Amount = -decisions[i].Amount
	}
	return decisions, nil
}

func TestKILDNEDN17Success(t *testing.T) {
	runner := KILDNEDN17ExampleRunner()
	manifest := KILDNEDN17BuildExperimentManifest("ABC", 42)

	res, err := runner.Run(context.Background(), manifest)
	if err != nil {
		t.Fatalf("runner failed: %v", err)
	}
	if len(res.ArmResults) != 1 {
		t.Fatalf("expected 1 arm result, got %d", len(res.ArmResults))
	}
	arm := res.ArmResults[0]
	if arm.Failure != "" {
		t.Fatalf("expected no failure, got %s", arm.Failure)
	}
	if len(arm.Decisions) != 2 {
		t.Fatalf("expected 2 decisions, got %d", len(arm.Decisions))
	}
	if arm.Position != 3 {
		t.Fatalf("expected position 3, got %f", arm.Position)
	}
	if arm.EquitySummary != 112 {
		t.Fatalf("expected equity 112, got %f", arm.EquitySummary)
	}
}

func TestKILDNEDN17Failure(t *testing.T) {
	loader := KILDNEDN17ExampleDataLoader(time.Unix(0, 0), 10, 100.0)
	badStrategy := func(_, _ string, _ map[string]string) Strategy {
		return &KILDNEDN17MockStrategy{UseFailure: true}
	}
	runner := NewRunner(loader, badStrategy)

	manifest := KILDNEDN17BuildExperimentManifest("XYZ", 99)
	res, err := runner.Run(context.Background(), manifest)
	if err != nil {
		t.Fatalf("runner returned error: %v", err)
	}
	arm := res.ArmResults[0]
	if arm.Failure == "" {
		t.Fatalf("expected failure message")
	}
	if len(arm.Decisions) != 0 {
		t.Fatalf("expected no decisions on failure, got %d", len(arm.Decisions))
	}
}

func TestKILDNEDN17NegativeEquity(t *testing.T) {
	loader := KILDNEDN17ExampleDataLoader(time.Unix(0, 0), 5, 50.0)
	factory := func(_, _ string, _ map[string]string) Strategy {
		return &kildnedn17NegativeStrategy{&KILDNEDN17MockStrategy{DecisionCount: 3, Action: "SELL"}}
	}
	runner := NewRunner(loader, factory)

	manifest := KILDNEDN17BuildExperimentManifest("NEG", 123)
	res, err := runner.Run(context.Background(), manifest)
	if err != nil {
		t.Fatalf("run error: %v", err)
	}
	arm := res.ArmResults[0]
	if arm.Position >= 0 {
		t.Fatalf("expected negative position, got %f", arm.Position)
	}
}
