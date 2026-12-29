package state64

import (
	"strings"
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

// genBars creates n synthetic domain.Bar entries for testing.
func genBars(n int, instrument string, startMs int64, intervalMs int64) []domain.Bar {
	bars := make([]domain.Bar, n)
	for i := 0; i < n; i++ {
		ct := startMs + int64(i)*intervalMs
		bars[i] = domain.Bar{
			Instrument:    instrument,
			Interval:      "",
			OpenTime:      ct - intervalMs,
			CloseTime:     ct,
			Open:          float64(i),
			High:          float64(i + 1),
			Low:           float64(i - 1),
			Close:         float64(i) + 0.5,
			Volume:        1000 + float64(i),
			QuoteVolume:   2000 + float64(i),
			TakerBuyQuote: 1000 + float64(i),
		}
	}
	return bars
}

func TestBuildKSLClosedObservationSuccess(t *testing.T) {
	const instr = "TEST"
	startMs := int64(1000000)
	h4 := genBars(1320, instr, startMs, 14400000) // 220 days in 4h bars
	d1 := genBars(220, instr, startMs, 86400000)  // 1d in ms
	asOfMs := h4[len(h4)-1].CloseTime

	s, err := Compute(h4, d1, asOfMs)
	if err != nil {
		t.Fatalf("Compute error: %v", err)
	}

	obs, err := BuildKSLClosedObservation(instr, h4, d1, asOfMs, "synthetic", strings.Repeat("a", 64))
	if err != nil {
		t.Fatalf("BuildKSLClosedObservation error: %v", err)
	}

	if obs.Instrument != instr {
		t.Errorf("Instrument mismatch: %s != %s", obs.Instrument, instr)
	}
	if obs.AsOfMs != asOfMs {
		t.Errorf("AsOfMs mismatch: %d != %d", obs.AsOfMs, asOfMs)
	}
	if obs.CloseMs != s.Last4HCloseMs {
		t.Errorf("CloseMs mismatch: %d != %d", obs.CloseMs, s.Last4HCloseMs)
	}
	if obs.State != s.State {
		t.Errorf("State mismatch: %d != %d", obs.State, s.State)
	}
	if obs.Label != s.Label {
		t.Errorf("Label mismatch: %s != %s", obs.Label, s.Label)
	}
	if obs.Trend1D != s.Trend1D || obs.Trend4H != s.Trend4H {
		t.Errorf("Trend mismatch: %s/%s != %s/%s", obs.Trend1D, obs.Trend4H, s.Trend1D, s.Trend4H)
	}
	if obs.Side != s.Side() {
		t.Errorf("Side mismatch: %v != %v", obs.Side, s.Side())
	}
	if obs.ContractVersion != domain.ContractVersionKslClosedObservation {
		t.Errorf("ContractVersion incorrect: %s", obs.ContractVersion)
	}
	if obs.Source != "synthetic" || obs.DataHash != strings.Repeat("a", 64) {
		t.Errorf("Source/DataHash mismatch: %s %s", obs.Source, obs.DataHash)
	}
}

func TestBuildKSLClosedObservationInstrumentMismatch(t *testing.T) {
	const instr = "A"
	const wrong = "B"
	h4 := genBars(1320, instr, 0, 14400000)
	d1 := genBars(220, instr, 0, 86400000)
	asOfMs := h4[len(h4)-1].CloseTime

	// tamper h4 with mismatched instrument
	h4[0].Instrument = wrong
	_, err := BuildKSLClosedObservation(instr, h4, d1, asOfMs, "synthetic", strings.Repeat("a", 64))
	if err == nil {
		t.Fatalf("Expected error for instrument mismatch")
	}
}

func TestBuildKSLClosedObservationInsufficientBars(t *testing.T) {
	const instr = "A"
	h4 := genBars(100, instr, 0, 14400000)
	d1 := genBars(200, instr, 0, 86400000)
	asOfMs := h4[len(h4)-1].CloseTime

	_, err := BuildKSLClosedObservation(instr, h4, d1, asOfMs, "synthetic", strings.Repeat("a", 64))
	if err == nil {
		t.Fatalf("Expected error due to insufficient bars")
	}
}

func TestBuildKSLClosedObservationFutureBarIgnored(t *testing.T) {
	const instr = "A"
	h4 := genBars(1320, instr, 0, 14400000)
	d1 := genBars(220, instr, 0, 86400000)

	// add future bar
	futureBar := domain.Bar{
		Instrument:    instr,
		Interval:      "",
		OpenTime:      h4[len(h4)-1].CloseTime + 1,
		CloseTime:     h4[len(h4)-1].CloseTime + 14400000,
		Open:          0,
		High:          0,
		Low:           0,
		Close:         0,
		Volume:        0,
		QuoteVolume:   0,
		TakerBuyQuote: 0,
	}
	h4 = append(h4, futureBar)

	asOfMs := h4[len(h4)-2].CloseTime // before future bar
	s, err := Compute(h4, d1, asOfMs)
	if err != nil {
		t.Fatalf("Compute error: %v", err)
	}
	obs, err := BuildKSLClosedObservation(instr, h4, d1, asOfMs, "synthetic", strings.Repeat("a", 64))
	if err != nil {
		t.Fatalf("BuildKSLClosedObservation error: %v", err)
	}
	if obs.CloseMs != s.Last4HCloseMs {
		t.Errorf("CloseMs mismatch: %d != %d", obs.CloseMs, s.Last4HCloseMs)
	}
	if len(h4) != 1321 {
		t.Errorf("Input slice mutated, expected length 1321 got %d", len(h4))
	}
}

func TestBuildKSLClosedObservationMalformedProvenance(t *testing.T) {
	const instr = "A"
	h4 := genBars(1320, instr, 0, 14400000)
	d1 := genBars(220, instr, 0, 86400000)
	asOfMs := h4[len(h4)-1].CloseTime
	if _, err := BuildKSLClosedObservation(instr, h4, d1, asOfMs, "live", strings.Repeat("a", 64)); err == nil {
		t.Fatalf("invalid source must reject")
	}
	if _, err := BuildKSLClosedObservation(instr, h4, d1, asOfMs, "synthetic", "bad"); err == nil {
		t.Fatalf("malformed hash must reject")
	}
	if _, err := BuildKSLClosedObservation(instr, h4, d1, asOfMs, "synthetic", strings.Repeat("z", 64)); err == nil {
		t.Fatalf("non-hex hash must reject")
	}
}

func TestBuildKSLClosedObservationFlatStateZero(t *testing.T) {
	const instr = "A"
	const price = 100.0
	flat := func(n int, intervalMs int64) []domain.Bar {
		bars := make([]domain.Bar, n)
		for i := range bars {
			ct := int64(i) * intervalMs
			bars[i] = domain.Bar{Instrument: instr, OpenTime: ct - intervalMs, CloseTime: ct, Open: price, High: price, Low: price, Close: price, Volume: 1000, QuoteVolume: 2000, TakerBuyQuote: 1000}
		}
		return bars
	}
	h4 := flat(1320, 14400000)
	d1 := flat(220, 86400000)
	asOfMs := h4[len(h4)-1].CloseTime
	obs, err := BuildKSLClosedObservation(instr, h4, d1, asOfMs, "synthetic", strings.Repeat("c", 64))
	if err != nil {
		t.Fatalf("flat state-zero build failed: %v", err)
	}
	if obs.State != 0 || obs.Label != "000000" || obs.Side != domain.Flat {
		t.Fatalf("expected flat state-zero observation, got %+v", obs)
	}
}
