package strategy

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
	"testing"
)

func KRAC075createBar(price float64, timestamp int64) domain.Bar {
	return domain.Bar{Close: price, CloseTime: timestamp}
}

func TestKRAC075SpreadAfterBTCShock_ShockDetected(t *testing.T) {
	btc := []domain.Bar{
		KRAC075createBar(100, 1),
		KRAC075createBar(103, 2), // 3% increase
	}
	alt1 := []domain.Bar{KRAC075createBar(50, 1), KRAC075createBar(51, 2)} // up
	alt2 := []domain.Bar{KRAC075createBar(60, 1), KRAC075createBar(59, 2)} // down
	alt3 := []domain.Bar{KRAC075createBar(70, 1), KRAC075createBar(70, 2)} // unchanged
	altBars := [][]domain.Bar{alt1, alt2, alt3}

	res, err := KRAC075SpreadAfterBTCShock(btc, altBars, 0.02, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.ShockSign != 1 {
		t.Fatalf("expected shock sign +1, got %d", res.ShockSign)
	}
	if res.AltCount != 1 { // only alt1 up
		t.Fatalf("expected alt count 1, got %d", res.AltCount)
	}
}

func TestKRAC075SpreadAfterBTCShock_NoShock(t *testing.T) {
	btc := []domain.Bar{
		KRAC075createBar(100, 1),
		KRAC075createBar(101, 2), // 1% increase less than 2%
	}
	altBars := [][]domain.Bar{}
	res, err := KRAC075SpreadAfterBTCShock(btc, altBars, 0.02, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.ShockSign != 0 {
		t.Fatalf("expected no shock, got sign %d", res.ShockSign)
	}
	if res.AltCount != 0 {
		t.Fatalf("expected alt count 0, got %d", res.AltCount)
	}
}

func TestKRAC075SpreadAfterBTCShock_Lag(t *testing.T) {
	btc := []domain.Bar{KRAC075createBar(100, 1), KRAC075createBar(110, 2)} //10% up
	alt1 := []domain.Bar{KRAC075createBar(50, 1), KRAC075createBar(51, 1)}  // no time diff, but we need design sibling? using lag 2
	alt2 := []domain.Bar{KRAC075createBar(60, 1), KRAC075createBar(62, 2)}
	altBars := [][]domain.Bar{alt1, alt2}
	res, err := KRAC075SpreadAfterBTCShock(btc, altBars, 0.05, 1)
	if err != nil {
		t.Fatalf("err %v", err)
	}
	// alt1 unchanged, alt2 up -> count 1
	if res.AltCount != 1 {
		t.Fatalf("expected 1, got %d", res.AltCount)
	}
}
