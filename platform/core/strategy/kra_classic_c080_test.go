package strategy

import "testing"

func TestKRAC080ClassicC080Exposure(t *testing.T) {
	longs := []KRAC080Position{{"BTC", 10, 50000}, {"ETH", 20, 4000}}
	shorts := []KRAC080Position{{"BTC", -5, 55000}, {"ETH", -15, 4500}}
	k := KRAC080NewClassicC080(longs, shorts)

	// Net = (10+20) - (5+15) = 30 - 20 = 10
	if got := k.NetExposure(); got != 10 {
		t.Fatalf("expected net exposure 10, got %v", got)
	}

	// Gross = 10+20+5+15 = 50
	if got := k.GrossExposure(); got != 50 {
		t.Fatalf("expected gross exposure 50, got %v", got)
	}

	// Cost = 10*50000 + 20*4000 + (-5)*55000 + (-15)*4500 = 500000 + 80000 - 275000 - 67500 = 237500
	if got := k.TotalCost(); got != 237500 {
		t.Fatalf("expected total cost 237500, got %v", got)
	}

	// Exposure ratio = |10| / 50 = 0.2
	if got := k.ExposureRatio(); got != 0.2 {
		t.Fatalf("expected exposure ratio 0.2, got %v", got)
	}
}

func TestKRAC080ClassicC080Empty(t *testing.T) {
	k := KRAC080NewClassicC080(nil, nil)

	if got := k.NetExposure(); got != 0 {
		t.Fatalf("expected net exposure 0, got %v", got)
	}
	if got := k.GrossExposure(); got != 0 {
		t.Fatalf("expected gross exposure 0, got %v", got)
	}
	if got := k.TotalCost(); got != 0 {
		t.Fatalf("expected total cost 0, got %v", got)
	}
	if got := k.ExposureRatio(); got != 0 {
		t.Fatalf("expected exposure ratio 0, got %v", got)
	}
}

func TestKRAC080ClassicC080Equal(t *testing.T) {
	longs := []KRAC080Position{{"BTC", 5, 50000}}
	shorts := []KRAC080Position{{"BTC", -3, 55000}}
	k1 := KRAC080NewClassicC080(longs, shorts)
	k2 := KRAC080NewClassicC080(longs, shorts)
	if !k1.Equal(k2) {
		t.Fatal("expected strategies to be equal")
	}

	k3 := KRAC080NewClassicC080([]KRAC080Position{{"BTC", 5, 50000}}, nil)
	if k1.Equal(k3) {
		t.Fatal("expected strategies to be not equal due to different shorts")
	}
}
