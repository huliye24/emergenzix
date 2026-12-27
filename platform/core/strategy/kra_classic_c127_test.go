package strategy

import "testing"

func TestKRAC127BreakAndRecoverSequence(t *testing.T) {
	c := KRAC127NewClassicC127(0.05, 0.05)
	prices := []float64{100, 94, 95, 90, 110}
	expected := []KRAC127ClassicC127Event{KRAC127EventNone, KRAC127EventBreak, KRAC127EventNone, KRAC127EventBreak, KRAC127EventRecover}

	for i, p := range prices {
		e := c.ProcessBar(p)
		if e != expected[i] {
			t.Fatalf("at index %d price %.2f expected event %v got %v", i, p, expected[i], e)
		}
	}
}

func TestKRAC127DuplicateAndContinueDown(t *testing.T) {
	c := KRAC127NewClassicC127(0.05, 0.05)
	prices := []float64{100, 94, 88, 95, 90, 110}
	expected := []KRAC127ClassicC127Event{KRAC127EventNone, KRAC127EventBreak, KRAC127EventNone, KRAC127EventNone, KRAC127EventNone, KRAC127EventRecover}

	for i, p := range prices {
		e := c.ProcessBar(p)
		if e != expected[i] {
			t.Fatalf("dup/continue test at index %d price %.2f expected event %v got %v", i, p, expected[i], e)
		}
	}
}
