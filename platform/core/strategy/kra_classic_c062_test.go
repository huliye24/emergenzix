package strategy

import (
	"math"
	"testing"
)

func TestKRAC062KRAClassicC062SeparatesRatesCashAndFees(t *testing.T) {
	samples := []KRAC062KRAClassicC062Sample{
		{TimeMs: 1000, Price: 100, PredictedRate: 0.01, ActualRate: 0, FeeBps: 0},
		{TimeMs: 2000, Price: 102, PredictedRate: 0.01, ActualRate: 0, FeeBps: 0},
		{TimeMs: 3000, Price: 104, PredictedRate: 0.01, ActualRate: 0.02, FeeBps: 1},
		{TimeMs: 4000, Price: 106, PredictedRate: 0.01, ActualRate: 0.02, FeeBps: 1},
	}
	res, err := KRAC062KRAClassicC062EventStudy(samples, 3000, 2500, 1000)
	if err != nil {
		t.Fatal(err)
	}
	if res.PredictedRate != 0.01 || res.ActualRate != 0.02 {
		t.Fatalf("rates not separated: %+v", res)
	}
	if math.Abs(res.PreReturn-(102.0/100.0-1)) > 1e-12 || math.Abs(res.PostReturn-(106.0/104.0-1)) > 1e-12 {
		t.Fatalf("window returns wrong: %+v", res)
	}
	if math.Abs(res.FundingCashFlow-(-20)) > 1e-12 || math.Abs(res.Fees-0.2) > 1e-12 {
		t.Fatalf("cash/fee wrong: %+v", res)
	}
}

func TestKRAC062KRAClassicC062InvalidWindows(t *testing.T) {
	samples := []KRAC062KRAClassicC062Sample{{TimeMs: 1000, Price: 100, FeeBps: 0}}
	if _, err := KRAC062KRAClassicC062EventStudy(samples, 2000, 100, 100); err == nil {
		t.Fatal("missing post window must reject")
	}
	dup := []KRAC062KRAClassicC062Sample{{TimeMs: 1000, Price: 100}, {TimeMs: 1000, Price: 101}, {TimeMs: 3000, Price: 102}}
	if _, err := KRAC062KRAClassicC062EventStudy(dup, 3000, 2500, 100); err == nil {
		t.Fatal("duplicate timestamp must reject")
	}
	if _, err := KRAC062KRAClassicC062EventStudy(samples, 2000, 0, 100); err == nil {
		t.Fatal("zero window must reject")
	}
}
