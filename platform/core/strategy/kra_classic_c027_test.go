package strategy

import (
	"math"
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func TestT900x341C027VWAPDeviationSignals(t *testing.T) {
	bars := []domain.Bar{
		{Instrument: "BTC", High: 10, Low: 8, Close: 9, Volume: 2},
		{Instrument: "BTC", High: 12, Low: 10, Close: 11, Volume: 3},
	}
	res, err := T900x341C027VWAPDeviation(bars, 0.05)
	if err != nil || res.Status != "OK" || math.Abs(res.VWAP-10.2) > 1e-12 || res.Signal != "short" {
		t.Fatalf("short deviation wrong: %+v err=%v", res, err)
	}
	if math.Abs(res.Deviation-(11.0-10.2)/10.2) > 1e-12 {
		t.Fatalf("deviation wrong: %+v", res)
	}
	flat, err := T900x341C027VWAPDeviation(bars, 0.1)
	if err != nil || flat.Signal != "flat" {
		t.Fatalf("flat signal wrong: %+v err=%v", flat, err)
	}
	low := []domain.Bar{
		{Instrument: "BTC", High: 10, Low: 8, Close: 9, Volume: 2},
		{Instrument: "BTC", High: 12, Low: 10, Close: 9, Volume: 3},
	}
	long, err := T900x341C027VWAPDeviation(low, 0.05)
	if err != nil || long.Signal != "long" {
		t.Fatalf("long deviation wrong: %+v err=%v", long, err)
	}
}

func TestT900x341C027VWAPDeviationUnknownInvalidAndImmutable(t *testing.T) {
	bars := []domain.Bar{{Instrument: "BTC", High: 10, Low: 8, Close: 9, Volume: 0}}
	before := append([]domain.Bar(nil), bars...)
	u, err := T900x341C027VWAPDeviation(bars, 0.05)
	if err != nil || u.Status != "UNKNOWN" {
		t.Fatalf("zero volume must be UNKNOWN: %+v err=%v", u, err)
	}
	if bars[0] != before[0] {
		t.Fatal("input mutated")
	}
	if _, err := T900x341C027VWAPDeviation(nil, 0.05); err == nil {
		t.Fatal("empty input must reject")
	}
	if _, err := T900x341C027VWAPDeviation([]domain.Bar{{High: 10, Low: 8, Close: 9, Volume: -1}}, 0.05); err == nil {
		t.Fatal("negative volume must reject")
	}
	if _, err := T900x341C027VWAPDeviation([]domain.Bar{{High: 10, Low: 8, Close: 9, Volume: 1}}, -1); err == nil {
		t.Fatal("negative threshold must reject")
	}
}
