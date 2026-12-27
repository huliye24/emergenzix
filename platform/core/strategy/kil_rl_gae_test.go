package strategy

import (
	"math"
	"testing"
)

func kilrl16Approx(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestKILRL16HandComputedAndLambdas(t *testing.T) {
	steps := []KILRL16Step{
		{EpisodeID: "e", Reward: 1, Value: 0.5},
		{EpisodeID: "e", Reward: 2, Value: 1, Done: true},
	}
	cfg := KILRL16Config{Gamma: 0.9, Lambda: 0.5, ValueVersion: "v1"}
	res, err := KILRL16Compute(steps, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if !kilrl16Approx(res.Advantages[1], 1) || !kilrl16Approx(res.Advantages[0], 1.85) {
		t.Fatalf("lambda=0.5 wrong: %+v", res)
	}
	if !kilrl16Approx(res.ValueTargets[0], 2.35) || !kilrl16Approx(res.ValueTargets[1], 2) {
		t.Fatalf("targets wrong: %+v", res)
	}
	cfg.Lambda = 0
	res, _ = KILRL16Compute(steps, cfg)
	if !kilrl16Approx(res.Advantages[0], 1.4) {
		t.Fatalf("lambda=0 wrong: %+v", res)
	}
	cfg.Lambda = 1
	res, _ = KILRL16Compute(steps, cfg)
	if !kilrl16Approx(res.Advantages[0], 2.3) {
		t.Fatalf("lambda=1 wrong: %+v", res)
	}
}

func TestKILRL16TerminalVsTruncation(t *testing.T) {
	term := []KILRL16Step{{EpisodeID: "e", Reward: 2, Value: 1, Done: true}}
	res, err := KILRL16Compute(term, KILRL16Config{Gamma: 0.9, Lambda: 0.5, ValueVersion: "v1"})
	if err != nil || !kilrl16Approx(res.Advantages[0], 1) {
		t.Fatalf("terminal wrong: %+v err=%v", res, err)
	}
	trunc := []KILRL16Step{{EpisodeID: "e", Reward: 2, Value: 1, NextValue: 3, Truncated: true, BootstrapKnown: true}}
	res, err = KILRL16Compute(trunc, KILRL16Config{Gamma: 0.9, Lambda: 0.5, ValueVersion: "v1"})
	if err != nil || !kilrl16Approx(res.Advantages[0], 2+0.9*3-1) {
		t.Fatalf("truncation bootstrap wrong: %+v err=%v", res, err)
	}
	missing := []KILRL16Step{{EpisodeID: "e", Reward: 2, Value: 1, Truncated: true}}
	if _, err := KILRL16Compute(missing, KILRL16Config{Gamma: 0.9, Lambda: 0.5, ValueVersion: "v1"}); err == nil {
		t.Fatal("missing bootstrap must be UNKNOWN/error")
	}
}

func TestKILRL16MixedEpisodesNegativeAndImmutable(t *testing.T) {
	steps := []KILRL16Step{
		{EpisodeID: "e1", Reward: -1, Value: 0.5, Done: true},
		{EpisodeID: "e2", Reward: 1, Value: 0.2, Done: true},
	}
	before := append([]KILRL16Step(nil), steps...)
	res, err := KILRL16Compute(steps, KILRL16Config{Gamma: 0.9, Lambda: 0.5, ValueVersion: "v1"})
	if err != nil {
		t.Fatal(err)
	}
	if !kilrl16Approx(res.Advantages[0], -1.5) || !kilrl16Approx(res.Advantages[1], 0.8) {
		t.Fatalf("mixed episodes leaked across boundary: %+v", res)
	}
	for i := range steps {
		if steps[i] != before[i] {
			t.Fatal("input mutated")
		}
	}
}

func TestKILRL16OverflowAndInvalidConfig(t *testing.T) {
	steps := []KILRL16Step{{EpisodeID: "e", Reward: math.MaxFloat64, Value: -math.MaxFloat64, Done: true}}
	if _, err := KILRL16Compute(steps, KILRL16Config{Gamma: 0.9, Lambda: 0.5, ValueVersion: "v1"}); err == nil {
		t.Fatal("overflow must fail")
	}
	if _, err := KILRL16Compute(steps, KILRL16Config{Gamma: 1.1, ValueVersion: "v1"}); err == nil {
		t.Fatal("invalid gamma must fail")
	}
}
