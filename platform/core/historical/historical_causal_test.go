package historical

import (
	"math"
	"reflect"
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func TestCausalReplayFutureBarsDoNotChangeClosedTrades(t *testing.T) {
	end := int64(1_800_000_000_000)
	h4 := makeBars(300, 4*60*60*1000, end, 100, 0.5)
	d1 := makeBars(300, dayMs, end, 100, 0.5)
	cutoff := h4[249].CloseTime

	base, err := Run("BTCUSDT", h4, d1, DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	altH4 := append([]domain.Bar(nil), h4...)
	altD1 := append([]domain.Bar(nil), d1...)
	for i := range altH4 {
		if altH4[i].CloseTime > cutoff {
			altH4[i].Open = 10000
			altH4[i].High = 10100
			altH4[i].Low = 9900
			altH4[i].Close = 10000
		}
	}
	for i := range altD1 {
		if altD1[i].CloseTime > cutoff {
			altD1[i].Close = 10000
		}
	}
	alt, err := Run("BTCUSDT", altH4, altD1, DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	closedBefore := func(r Result) []Trade {
		out := []Trade{}
		for _, tr := range r.TradesList {
			if tr.ExitMs <= cutoff {
				out = append(out, tr)
			}
		}
		return out
	}
	if !reflect.DeepEqual(closedBefore(base), closedBefore(alt)) {
		t.Fatal("future bars changed trades closed at or before cutoff")
	}
	// The future perturbation must be visible after the cutoff; this catches
	// accidentally truncating the replay.
	if base.FinalEquity == alt.FinalEquity && base.Trades == alt.Trades {
		t.Fatal("future bars had no effect at all; test fixture is not exercising the future")
	}
}

func TestCausalReplayDeterministicAndOrderInvariant(t *testing.T) {
	end := int64(1_800_000_000_000)
	h4 := makeBars(300, 4*60*60*1000, end, 100, 0.5)
	d1 := makeBars(300, dayMs, end, 100, 0.5)
	a, err := Run("BTCUSDT", h4, d1, DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	b, err := Run("BTCUSDT", h4, d1, DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(a, b) {
		t.Fatal("identical inputs produced different results")
	}
	rh, rd := append([]domain.Bar(nil), h4...), append([]domain.Bar(nil), d1...)
	for i, j := 0, len(rh)-1; i < j; i, j = i+1, j-1 {
		rh[i], rh[j] = rh[j], rh[i]
	}
	for i, j := 0, len(rd)-1; i < j; i, j = i+1, j-1 {
		rd[i], rd[j] = rd[j], rd[i]
	}
	reversed, err := Run("BTCUSDT", rh, rd, DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(a, reversed) {
		t.Fatal("input order changed replay result")
	}
}

func TestCausalReplayFiniteResult(t *testing.T) {
	end := int64(1_800_000_000_000)
	h4 := makeBars(300, 4*60*60*1000, end, 100, 0.5)
	d1 := makeBars(300, dayMs, end, 100, 0.5)
	r, err := Run("ETHUSDT", h4, d1, DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	if r.Trades != len(r.TradesList) || r.Bars != 300 {
		t.Fatalf("manifest counts inconsistent: %+v", r)
	}
	if math.IsNaN(r.FinalEquity) || math.IsInf(r.FinalEquity, 0) {
		t.Fatalf("non-finite equity: %+v", r)
	}
	if r.Trades < 0 || r.FinalEquity <= 0 {
		t.Fatalf("invalid result: %+v", r)
	}
}
