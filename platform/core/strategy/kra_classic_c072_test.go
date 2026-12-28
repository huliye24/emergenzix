package strategy

import "testing"

func TestKRAC072RelativeTrend_Equal(t *testing.T) {
	btc := []float64{100, 102, 104, 106}
	eth := []float64{200, 204, 208, 212}
	// period 2
	res, err := KRAC072RelativeTrend(btc, eth, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res != 0 {
		t.Fatalf("expected 0, got %d", res)
	}
}

func TestKRAC072RelativeTrend_BtcGreater(t *testing.T) {
	btc := []float64{100, 110, 120, 130}
	eth := []float64{200, 205, 210, 215}
	res, err := KRAC072RelativeTrend(btc, eth, 1)
	if err != nil {
		t.Fatalf("err %v", err)
	}
	if res != 1 {
		t.Fatalf("expected 1, got %d", res)
	}
}

func TestKRAC072RelativeTrend_EthGreater(t *testing.T) {
	btc := []float64{100, 101, 102, 103}
	eth := []float64{200, 210, 220, 230}
	res, err := KRAC072RelativeTrend(btc, eth, 1)
	if err != nil {
		t.Fatalf("err %v", err)
	}
	if res != -1 {
		t.Fatalf("expected -1, got %d", res)
	}
}

func TestKRAC072RelativeTrend_ErrorInvalidPeriod(t *testing.T) {
	btc := []float64{100, 101}
	eth := []float64{200, 201}
	if _, err := KRAC072RelativeTrend(btc, eth, 2); err == nil {
		t.Fatal("expected error for period too large")
	}
}

func TestKRAC072RelativeTrend_ErrorLengthMismatch(t *testing.T) {
	btc := []float64{100, 101, 102}
	eth := []float64{200, 201}
	if _, err := KRAC072RelativeTrend(btc, eth, 1); err == nil {
		t.Fatal("expected error for length mismatch")
	}
}
