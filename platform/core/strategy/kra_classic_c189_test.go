package strategy

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
	"testing"
)

func TestVolatilityStandardizedStop(t *testing.T) {
	// Prepare 21 bars: first 20 with close 10 to 29, last with close 10 (not a stop)
	bars := make([]domain.Bar, 0, 21)
	for i := 0; i < 20; i++ {
		bars = append(bars, domain.Bar{Close: float64(10 + i)})
	}
	bars = append(bars, domain.Bar{Close: 10})
	if VolatilityStandardizedStop(bars, 20, 2) {
		t.Fatalf("expected no stop when close close to mean")
	}
	// Current close deviates significantly
	bars[len(bars)-1].Close = 50
	if !VolatilityStandardizedStop(bars, 20, 2) {
		t.Fatalf("expected stop when close far above mean")
	}
	// Edge: insufficient data
	insufficient := bars[:5]
	if VolatilityStandardizedStop(insufficient, 20, 2) {
		t.Fatalf("expected false when insufficient bars")
	}
	// Zero sigma threshold should return true when deviation >0
	if !VolatilityStandardizedStop(bars, 20, 0) {
		t.Fatalf("expected stop when sigma=0 and deviation>0")
	}
}
