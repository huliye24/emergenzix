package strategy

import (
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func TestT900x366C056PointFigureBreakoutReversalAndGap(t *testing.T) {
	bars := []domain.Bar{
		{Instrument: "BTC", Open: 100, High: 108, Low: 98, Close: 100},
		{Instrument: "BTC", Open: 101, High: 109, Low: 101, Close: 108},
		{Instrument: "BTC", Open: 108, High: 112, Low: 102, Close: 110},
		{Instrument: "BTC", Open: 106, High: 107, Low: 75, Close: 76},
	}
	cols, err := T900x366BuildC056PointFigure(bars, T900x366C056Config{BoxSize: 10, ReversalBoxes: 3})
	if err != nil || len(cols) < 2 {
		t.Fatalf("point & figure build wrong: %+v err=%v", cols, err)
	}
	foundBreak := false
	for _, c := range cols {
		if c.Direction > 0 && c.Breakout {
			foundBreak = true
		}
	}
	if !foundBreak {
		t.Fatalf("expected upward breakout: %+v", cols)
	}
	last := cols[len(cols)-1]
	if last.Direction != -1 || !last.Reversal {
		t.Fatalf("expected downward reversal column: %+v", last)
	}
	if !last.Gap {
		t.Fatalf("expected gap flag on multi-box reversal: %+v", last)
	}
}

func TestT900x366C056PointFigureInvalidAndImmutable(t *testing.T) {
	bars := []domain.Bar{{Instrument: "BTC", Open: 100, High: 108, Low: 98, Close: 100}}
	before := append([]domain.Bar(nil), bars...)
	if _, err := T900x366BuildC056PointFigure(bars, T900x366C056Config{BoxSize: 10, ReversalBoxes: 3}); err != nil {
		t.Fatal(err)
	}
	if bars[0] != before[0] {
		t.Fatal("input mutated")
	}
	if _, err := T900x366BuildC056PointFigure(nil, T900x366C056Config{BoxSize: 10, ReversalBoxes: 3}); err == nil {
		t.Fatal("empty input must reject")
	}
	if _, err := T900x366BuildC056PointFigure(bars, T900x366C056Config{BoxSize: 0, ReversalBoxes: 3}); err == nil {
		t.Fatal("invalid box size must reject")
	}
	if _, err := T900x366BuildC056PointFigure([]domain.Bar{{Open: 1, High: 1, Low: 2, Close: 1}}, T900x366C056Config{BoxSize: 1, ReversalBoxes: 1}); err == nil {
		t.Fatal("high<low must reject")
	}
}
