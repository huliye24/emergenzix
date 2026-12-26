package strategy

import "testing"

func TestConditionalAdvantage_StableWin(t *testing.T) {
	adv := ConditionalAdvantage{PrevWin: true, NextNet: 0.2}
	if !adv.Stable() {
		t.Fatalf("expected stability for win with positive net")
	}
}

func TestConditionalAdvantage_StabilityLoss(t *testing.T) {
	adv := ConditionalAdvantage{PrevWin: false, NextNet: -0.3}
	if !adv.Stable() {
		t.Fatalf("expected stability for loss with negative net")
	}
}

func TestConditionalAdvantage_UnstableWin(t *testing.T) {
	adv := ConditionalAdvantage{PrevWin: true, NextNet: -0.1}
	if adv.Stable() {
		t.Fatalf("expected instability for win with negative net")
	}
}

func TestConditionalAdvantage_UnstableLoss(t *testing.T) {
	adv := ConditionalAdvantage{PrevWin: false, NextNet: 0.4}
	if adv.Stable() {
		t.Fatalf("expected instability for loss with positive net")
	}
}

func TestConditionalAdvantage_ZeroNetWin(t *testing.T) {
	adv := ConditionalAdvantage{PrevWin: true, NextNet: 0}
	if !adv.Stable() {
		t.Fatalf("zero net should be considered stable for a win")
	}
}

func TestConditionalAdvantage_ZeroNetLoss(t *testing.T) {
	adv := ConditionalAdvantage{PrevWin: false, NextNet: 0}
	if !adv.Stable() {
		t.Fatalf("zero net should be considered stable for a loss")
	}
}

func TestConditionalAdvantage_NilPointer(t *testing.T) {
	var adv *ConditionalAdvantage
	if adv.Stable() {
		t.Fatalf("nil pointer should return false stability")
	}
}

func TestConditionalAdvantage_StabilityScore(t *testing.T) {
	adv := ConditionalAdvantage{PrevWin: true, NextNet: 0.7}
	score := adv.StabilityScore()
	if score != 0.7 {
		t.Fatalf("unexpected stability score, got %f", score)
	}
	adv2 := ConditionalAdvantage{PrevWin: false, NextNet: -2}
	if adv2.StabilityScore() != 1.0 {
		t.Fatalf("score capped at 1.0 for magnitude >1")
	}
}
