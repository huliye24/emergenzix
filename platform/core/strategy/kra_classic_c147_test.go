package strategy

import "testing"

func TestKRAC147KRAClassicC147_Detect(t *testing.T) {
	k := &KRAC147KRAClassicC147{}

	// 1. Exhaustion: up‑trend of 6 followed by a drop that does not recover
	pricesExhaustion := []float64{1, 2, 3, 4, 5, 6, 5, 4, 3}
	res := k.Detect(pricesExhaustion)
	if !res.Exhaustion || res.ShortSqueeze || res.Unconfirmed {
		t.Errorf("expected exhaustion true, got %+v", res)
	}

	// 2. Short squeeze: up‑trend then a drop, then a rapid recovery to peak
	pricesShort := []float64{1, 2, 3, 4, 5, 6, 5.5, 6}
	res = k.Detect(pricesShort)
	if !res.ShortSqueeze || res.Exhaustion || res.Unconfirmed {
		t.Errorf("expected short squeeze true, got %+v", res)
	}

	// 3. Unconfirmed: data too short to form a full up‑trend
	pricesUnconf := []float64{1, 2}
	res = k.Detect(pricesUnconf)
	if !res.Unconfirmed || res.Exhaustion || res.ShortSqueeze {
		t.Errorf("expected unconfirmed true, got %+v", res)
	}
}
