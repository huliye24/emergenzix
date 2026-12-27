package strategy

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
	"testing"
)

func makeBar(open, high, low, close, volume float64) domain.Bar {
	return domain.Bar{Open: open, High: high, Low: low, Close: close, Volume: volume}
}

func TestKRAClassicC290_Evaluate(t *testing.T) {
	c := &KRAClassicC290{}
	inst := "TEST"

	// 1. Upward trend continues – expect long entry
	bars1 := []domain.Bar{
		makeBar(100, 105, 95, 105, 1), // initial up
		makeBar(106, 110, 104, 108, 1),
		makeBar(109, 115, 107, 112, 1),
	}
	d1 := c.Evaluate(bars1, inst)
	if d1 == nil || d1.Side != domain.Long {
		t.Errorf("expected long entry for upward trend, got %v", d1)
	}

	// 2. Downward trend continues – expect short entry
	bars2 := []domain.Bar{
		makeBar(105, 106, 100, 100, 1),
		makeBar(99, 101, 98, 97, 1),
		makeBar(96, 98, 95, 93, 1),
	}
	d2 := c.Evaluate(bars2, inst)
	if d2 == nil || d2.Side != domain.Short {
		t.Errorf("expected short entry for downward trend, got %v", d2)
	}

	// 3. Reversal – expect no decision
	bars3 := []domain.Bar{
		makeBar(100, 105, 95, 105, 1),
		makeBar(104, 106, 103, 101, 1),
		makeBar(100, 102, 99, 98, 1),
	}
	d3 := c.Evaluate(bars3, inst)
	if d3 != nil {
		t.Errorf("expected no decision on reversal, got %v", d3)
	}

	// 4. Flat initial movement – no decision
	bars4 := []domain.Bar{
		makeBar(100, 100, 100, 100, 1),
		makeBar(100, 101, 99, 100, 1),
	}
	d4 := c.Evaluate(bars4, inst)
	if d4 != nil {
		t.Errorf("expected no decision for flat initial movement, got %v", d4)
	}

	// 5. Single bar – no decision
	bars5 := []domain.Bar{makeBar(100, 105, 95, 105, 1)}
	d5 := c.Evaluate(bars5, inst)
	if d5 != nil {
		t.Errorf("expected no decision for single bar, got %v", d5)
	}
}
