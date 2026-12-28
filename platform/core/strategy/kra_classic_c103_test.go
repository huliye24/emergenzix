package strategy

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
	"testing"
)

func TestKRAC103ClassicC103(t *testing.T) {
	i1 := KRAC103ClassicC103Input{Bars: []domain.Bar{{Close: 100}, {Close: 105}, {Close: 110}}}
	res1 := KRAC103ClassicC103(i1)
	if res1.Signal != "trend" {
		t.Errorf("expected trend, got %s", res1.Signal)
	}
	i2 := KRAC103ClassicC103Input{Bars: []domain.Bar{{Close: 100}, {Close: 95}, {Close: 90}}}
	res2 := KRAC103ClassicC103(i2)
	if res2.Signal != "reversal" {
		t.Errorf("expected reversal, got %s", res2.Signal)
	}
	i3 := KRAC103ClassicC103Input{Bars: []domain.Bar{{Close: 100}, {Close: 100}}}
	res3 := KRAC103ClassicC103(i3)
	if res3.Signal != "neutral" {
		t.Errorf("expected neutral, got %s", res3.Signal)
	}
}
