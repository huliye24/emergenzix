package strategy

import (
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func T900x325c012Bars(last domain.Bar) []domain.Bar {
	bars := make([]domain.Bar, 4)
	for i := range bars {
		bars[i] = domain.Bar{Instrument: "BTC", Open: 100, High: 101, Low: 99, Close: 100}
	}
	bars = append(bars, last)
	return bars
}

func TestT900x325C012KeltnerSignalsAndBaselines(t *testing.T) {
	up := T900x325c012Bars(domain.Bar{Instrument: "BTC", Open: 115, High: 121, Low: 99, Close: 120})
	res, err := T900x325C012Keltner(up, 3, 3, 0.25)
	if err != nil || res.Status != "OK" || res.Signal != "long" {
		t.Fatalf("Keltner long wrong: %+v err=%v", res, err)
	}
	if res.DonchianUpper != 121 || res.DonchianUpper <= res.Upper {
		t.Fatalf("baseline contrast wrong: %+v", res)
	}
	if res.BollingerUpper <= 0 || res.BollingerLower >= res.BollingerUpper {
		t.Fatalf("Bollinger bands wrong: %+v", res)
	}
	down := T900x325c012Bars(domain.Bar{Instrument: "BTC", Open: 85, High: 101, Low: 79, Close: 80})
	dres, err := T900x325C012Keltner(down, 3, 3, 0.25)
	if err != nil || dres.Signal != "short" {
		t.Fatalf("Keltner short wrong: %+v err=%v", dres, err)
	}
	flat := T900x325c012Bars(domain.Bar{Instrument: "BTC", Open: 100, High: 101, Low: 99, Close: 100})
	fres, err := T900x325C012Keltner(flat, 3, 3, 0.25)
	if err != nil || fres.Signal != "flat" {
		t.Fatalf("Keltner flat wrong: %+v err=%v", fres, err)
	}
	// Calling on a prefix must not depend on later bars.
	prefix, err := T900x325C012Keltner(up[:4], 3, 3, 0.25)
	if err != nil || prefix.Status != "OK" {
		t.Fatalf("prefix evaluation wrong: %+v err=%v", prefix, err)
	}
}

func TestT900x325C012KeltnerInvalidAndImmutable(t *testing.T) {
	bars := T900x325c012Bars(domain.Bar{Instrument: "BTC", Open: 115, High: 121, Low: 99, Close: 120})
	before := append([]domain.Bar(nil), bars...)
	if _, err := T900x325C012Keltner(bars, 3, 3, 0.25); err != nil {
		t.Fatal(err)
	}
	for i := range bars {
		if bars[i] != before[i] {
			t.Fatal("input mutated")
		}
	}
	if _, err := T900x325C012Keltner(bars, 0, 3, 0.25); err == nil {
		t.Fatal("zero EMA period must reject")
	}
	if _, err := T900x325C012Keltner(bars, 3, 3, 0); err == nil {
		t.Fatal("zero multiplier must reject")
	}
	if _, err := T900x325C012Keltner(bars[:2], 3, 3, 0.25); err == nil {
		t.Fatal("insufficient history must reject")
	}
}
