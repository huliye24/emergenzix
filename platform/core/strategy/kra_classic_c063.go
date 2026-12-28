package strategy

import (
	"errors"
	"math"
)

type KRAC063KRAClassicC063Leg struct {
	Exchange    string
	Side        string
	FundingRate float64
	FeeBps      float64
	LatencyMs   int64
	FxToUSDT    float64
}

type KRAC063KRAClassicC063Result struct {
	GrossFunding float64
	Fees         float64
	FxCost       float64
	LatencyMs    int64
	Net          float64
	Status       string
}

// KRAClassicC063Simulate models a frozen two-leg funding-rate spread with
// explicit fees, latency and currency conversion. It never treats the nominal
// rate difference as risk-free profit.
func KRAC063KRAClassicC063Simulate(long, short KRAC063KRAClassicC063Leg, notionalUSDT float64) (KRAC063KRAClassicC063Result, error) {
	out := KRAC063KRAClassicC063Result{Status: "OK"}
	finite := func(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
	if notionalUSDT <= 0 || !finite(notionalUSDT) || long.Exchange == "" || short.Exchange == "" ||
		long.Exchange == short.Exchange || !((long.Side == "long" && short.Side == "short") || (long.Side == "short" && short.Side == "long")) ||
		!finite(long.FundingRate) || !finite(short.FundingRate) || long.FeeBps < 0 || short.FeeBps < 0 ||
		!finite(long.FeeBps) || !finite(short.FeeBps) || long.LatencyMs < 0 || short.LatencyMs < 0 ||
		long.FxToUSDT <= 0 || short.FxToUSDT <= 0 || !finite(long.FxToUSDT) || !finite(short.FxToUSDT) {
		return out, errors.New("invalid funding-spread legs or notional")
	}
	shortRate, longRate := short.FundingRate, long.FundingRate
	if long.Side == "short" {
		shortRate, longRate = long.FundingRate, short.FundingRate
	}
	out.GrossFunding = (shortRate - longRate) * notionalUSDT
	out.Fees = (long.FeeBps + short.FeeBps) / 10000 * notionalUSDT
	out.FxCost = math.Abs(long.FxToUSDT-short.FxToUSDT) * notionalUSDT
	out.LatencyMs = long.LatencyMs + short.LatencyMs
	out.Net = out.GrossFunding - out.Fees - out.FxCost
	if !finite(out.Net) || !finite(out.GrossFunding) || !finite(out.Fees) || !finite(out.FxCost) {
		return out, errors.New("arithmetic overflow")
	}
	return out, nil
}
