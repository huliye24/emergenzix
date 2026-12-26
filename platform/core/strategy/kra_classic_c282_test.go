package strategy

import "testing"

func TestKraClassicC282(t *testing.T) {
	single := TrendMetrics{Return: 0.05, Drawdown: 0.10, Funding: 0.001}
	multi := TrendMetrics{Return: 0.07, Drawdown: 0.08, Funding: 0.0009}
	if !KraClassicC282(single, multi) {
		t.Errorf("expected multi to outperform single")
	}

	// Case where multi returns less
	multi = TrendMetrics{Return: 0.04, Drawdown: 0.08, Funding: 0.0008}
	if KraClassicC282(single, multi) {
		t.Errorf("expected multi to not outperform when return is lower")
	}

	// Case where drawdown worse
	multi = TrendMetrics{Return: 0.06, Drawdown: 0.12, Funding: 0.0008}
	if KraClassicC282(single, multi) {
		t.Errorf("expected multi to not outperform when drawdown worse")
	}

	// Case where funding worse
	multi = TrendMetrics{Return: 0.06, Drawdown: 0.09, Funding: 0.002}
	if KraClassicC282(single, multi) {
		t.Errorf("expected multi to not outperform when funding higher")
	}
}
