package historical

import (
	"math"
	"testing"
)

func TestT900x169CUSUMNoCrossingAndShifts(t *testing.T) {
	none, err := T900x169CUSUMDetect([]float64{0, 0, 0}, 0, 1, 5)
	if err != nil || none.Crossing || none.Index != -1 {
		t.Fatalf("no crossing wrong: %+v err=%v", none, err)
	}
	pos, err := T900x169CUSUMDetect([]float64{3, 3, 3}, 0, 0, 5)
	if err != nil || !pos.Crossing || pos.Index != 1 || pos.Direction != 1 || pos.CPlus != 6 {
		t.Fatalf("positive shift wrong: %+v err=%v", pos, err)
	}
	neg, err := T900x169CUSUMDetect([]float64{-3, -3, -3}, 0, 0, 5)
	if err != nil || !neg.Crossing || neg.Index != 1 || neg.Direction != -1 || neg.CMinus != 6 {
		t.Fatalf("negative shift wrong: %+v err=%v", neg, err)
	}
}

func TestT900x169CUSUMEqualityResetAndEarlyStop(t *testing.T) {
	eq, err := T900x169CUSUMDetect([]float64{5}, 0, 0, 5)
	if err != nil || !eq.Crossing || eq.Direction != 1 || eq.Index != 0 {
		t.Fatalf("equality boundary wrong: %+v err=%v", eq, err)
	}
	alt, err := T900x169CUSUMDetect([]float64{4, -4, 4, -4}, 0, 0, 5)
	if err != nil || alt.Crossing {
		t.Fatalf("alternating reset wrong: %+v err=%v", alt, err)
	}
	early, err := T900x169CUSUMDetect([]float64{6, 100, 100}, 0, 0, 5)
	if err != nil || !early.Crossing || early.Index != 0 || len(early.Scores) != 2 {
		t.Fatalf("early crossing must stop: %+v err=%v", early, err)
	}
}

func TestT900x169CUSUMInvalidAndNoMutation(t *testing.T) {
	obs := []float64{1, 2, 3}
	before := append([]float64(nil), obs...)
	if _, err := T900x169CUSUMDetect(obs, 0, 0, 5); err != nil {
		t.Fatal(err)
	}
	for i := range obs {
		if obs[i] != before[i] {
			t.Fatal("input mutated")
		}
	}
	bad := []struct {
		o        []float64
		mu, k, h float64
	}{
		{nil, 0, 0, 5},
		{[]float64{math.NaN()}, 0, 0, 5},
		{[]float64{1}, math.Inf(1), 0, 5},
		{[]float64{1}, 0, -1, 5},
		{[]float64{1}, 0, 0, 0},
	}
	for i, b := range bad {
		if _, err := T900x169CUSUMDetect(b.o, b.mu, b.k, b.h); err == nil {
			t.Fatalf("bad case %d should reject", i)
		}
	}
}
