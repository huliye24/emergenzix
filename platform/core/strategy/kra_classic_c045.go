package strategy

import (
	"errors"
	"math"
	"strings"
)

// Legacy constant is an historical fixture, not a market recommendation.
func T900x358FundingRateThreshold() float64 { return .05 }
func T900x358IsFundingRateCongested(rate float64) bool {
	return !math.IsNaN(rate) && !math.IsInf(rate, 0) && rate > T900x358FundingRateThreshold()
}

// Legacy rate-turn diagnostic only; no price reversal or funding cash implied.
func T900x358DetectReversal(rates []float64, lookback int) bool {
	if lookback < 2 || lookback >= len(rates) || len(rates) > 1024 {
		return false
	}
	for _, v := range rates {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return false
		}
	}
	n := len(rates)
	for i := n - lookback - 1; i < n-2; i++ {
		if rates[i] <= rates[i+1] {
			return false
		}
	}
	return rates[n-1] > rates[n-2]
}

type C045Identity struct{ Scope, Instrument, Venue, PriceSource, FundingSource, CashSource, DatasetVersion, PriceUnit, CashUnit, RateUnit string }
type C045Plan struct {
	Identity                                  C045Identity
	FrozenAt, PreAt, AnchorAt, PostAt, Cutoff int64
	CrowdedRatePPM, MinimumPriceMoveTicks     int64
	PositionSide                              string
}
type C045Price struct {
	Identity                         C045Identity
	EventAt, AvailableAt, PriceTicks int64
}
type C045Rate struct {
	Identity                      C045Identity
	EventAt, AvailableAt, RatePPM int64
}
type C045FundingCash struct {
	Identity                             C045Identity
	SettlementAt, AvailableAt, CashAtoms int64 // signed synthetic cash: positive receipt, negative payment, zero explicit no cash
	PositionSide, ReceiptID              string
}
type C045Report struct {
	Status, Crowding, PreTrend, Outcome, FundingCashStatus, ExecutionStatus                     string
	ExpectedPrices, ObservedPrices, ExpectedRates, ObservedRates, ExpectedCash, ObservedCash    int
	FundingRatePPM, FundingCashAtoms, PreMoveTicks, PostMoveTicks, ProxyKnownAt, OutcomeKnownAt int64
	RateKnownAt, CashKnownAt                                                                    int64
	PreMoveKnown, PostMoveKnown, EconomicOutcomeKnown, ActualVerified                           bool
}

func c045id(s string) bool {
	return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s && !strings.ContainsAny(s, "\x00\n\r\t")
}
func c045valid(i C045Identity) bool {
	return i.Scope == "SYNTHETIC_OFFLINE" && c045id(i.Instrument) && c045id(i.Venue) && c045id(i.PriceSource) && c045id(i.FundingSource) && c045id(i.CashSource) && i.PriceSource != i.FundingSource && i.FundingSource != i.CashSource && i.PriceSource != i.CashSource && c045id(i.DatasetVersion) && i.PriceUnit == "TICK" && i.CashUnit == "ATOM" && i.RateUnit == "PPM_PER_SETTLEMENT"
}
func c045dir(x, t int64) string {
	if x >= t {
		return "UP"
	}
	if x <= -t {
		return "DOWN"
	}
	return "WEAK"
}
func C045Audit(p C045Plan, prices []C045Price, rates []C045Rate, cash []C045FundingCash) (C045Report, error) {
	bad := func() (C045Report, error) {
		return C045Report{Status: "INVALID"}, errors.New("invalid C045 synthetic evidence")
	}
	if !c045valid(p.Identity) || p.FrozenAt <= 0 || p.PreAt <= p.FrozenAt || p.AnchorAt <= p.PreAt || p.PostAt <= p.AnchorAt || p.Cutoff < p.AnchorAt || p.CrowdedRatePPM <= 0 || p.CrowdedRatePPM > 1000000 || p.MinimumPriceMoveTicks <= 0 || p.MinimumPriceMoveTicks > 1000000000000 || (p.PositionSide != "LONG" && p.PositionSide != "SHORT") || len(prices) > 3 || len(rates) > 1 || len(cash) > 1 {
		return bad()
	}
	r := C045Report{Status: "SYNTHETIC_ONLY", Crowding: "UNKNOWN", PreTrend: "UNKNOWN", Outcome: "UNKNOWN", FundingCashStatus: "UNKNOWN", ExecutionStatus: "NO_EXECUTION_EVIDENCE", ExpectedPrices: 3, ExpectedRates: 1, ExpectedCash: 1}
	observed := map[int64]int64{}
	availability := map[int64]int64{}
	seen := map[int64]bool{}
	for _, v := range prices {
		if v.Identity != p.Identity || (v.EventAt != p.PreAt && v.EventAt != p.AnchorAt && v.EventAt != p.PostAt) || seen[v.EventAt] || v.AvailableAt < v.EventAt {
			return bad()
		}
		seen[v.EventAt] = true
		if v.AvailableAt > p.Cutoff {
			continue
		}
		if v.PriceTicks <= 0 || v.PriceTicks > 1000000000000 {
			return bad()
		}
		observed[v.EventAt] = v.PriceTicks
		availability[v.EventAt] = v.AvailableAt
		r.ObservedPrices++
	}
	for _, v := range rates {
		if v.Identity != p.Identity || v.EventAt != p.AnchorAt || v.AvailableAt < v.EventAt {
			return bad()
		}
		if v.AvailableAt > p.Cutoff {
			continue
		}
		if v.RatePPM < -1000000 || v.RatePPM > 1000000 {
			return bad()
		}
		r.ObservedRates = 1
		r.RateKnownAt = v.AvailableAt
		r.FundingRatePPM = v.RatePPM
		r.Crowding = "NOT_CROWDED"
		if v.RatePPM >= p.CrowdedRatePPM {
			r.Crowding = "POSITIVE_RATE_PROXY"
		} else if v.RatePPM <= -p.CrowdedRatePPM {
			r.Crowding = "NEGATIVE_RATE_PROXY"
		}
	}
	// Funding cash is an independently supplied signed synthetic settlement,
	// not inferred from rate or attributed to an actually held position.
	for _, v := range cash {
		if v.Identity != p.Identity || v.SettlementAt != p.AnchorAt || v.AvailableAt < v.SettlementAt {
			return bad()
		}
		if v.AvailableAt > p.Cutoff {
			continue
		}
		if v.PositionSide != p.PositionSide || !c045id(v.ReceiptID) || v.CashAtoms < -1000000000000 || v.CashAtoms > 1000000000000 {
			return bad()
		}
		r.ObservedCash = 1
		r.FundingCashStatus = "SUPPLIED_SYNTHETIC_SETTLEMENT"
		r.FundingCashAtoms = v.CashAtoms
		r.CashKnownAt = v.AvailableAt
	}
	pre, a := observed[p.PreAt]
	anchor, b := observed[p.AnchorAt]
	post, c := observed[p.PostAt]
	if a && b {
		r.PreMoveKnown = true
		r.PreMoveTicks = anchor - pre
		r.PreTrend = c045dir(r.PreMoveTicks, p.MinimumPriceMoveTicks)
	}
	if b && c {
		r.PostMoveKnown = true
		r.PostMoveTicks = post - anchor
	}
	if r.ObservedRates == 1 && a && b {
		r.ProxyKnownAt = r.RateKnownAt
		if availability[p.PreAt] > r.ProxyKnownAt {
			r.ProxyKnownAt = availability[p.PreAt]
		}
		if availability[p.AnchorAt] > r.ProxyKnownAt {
			r.ProxyKnownAt = availability[p.AnchorAt]
		}
	}
	if r.ObservedPrices != 3 || r.ObservedRates != 1 || r.ProxyKnownAt >= p.PostAt {
		return r, nil
	}
	r.OutcomeKnownAt = availability[p.PostAt]
	if r.Crowding == "NOT_CROWDED" {
		r.Outcome = "NO_CROWDING_PROXY"
		return r, nil
	}
	want := "UP"
	if r.Crowding == "NEGATIVE_RATE_PROXY" {
		want = "DOWN"
	}
	if r.PreTrend != want {
		r.Outcome = "NO_ALIGNED_PRETREND"
		return r, nil
	}
	after := c045dir(r.PostMoveTicks, p.MinimumPriceMoveTicks)
	if after == want {
		r.Outcome = "TREND_CONTINUED"
	} else if after == "WEAK" {
		r.Outcome = "NO_MATERIAL_REVERSAL"
	} else {
		r.Outcome = "PRICE_DIRECTION_REVERSED"
	}
	return r, nil
}
