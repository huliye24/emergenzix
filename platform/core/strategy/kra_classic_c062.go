package strategy

import (
	"errors"
	"math"
)

type KRAC062KRAClassicC062Sample struct {
	TimeMs        int64
	Price         float64
	PredictedRate float64
	ActualRate    float64
	FeeBps        float64
}

type KRAC062KRAClassicC062Result struct {
	PreReturn       float64
	PostReturn      float64
	FundingCashFlow float64
	Fees            float64
	PredictedRate   float64
	ActualRate      float64
	Net             float64
	Status          string
}

// KRAClassicC062EventStudy compares a frozen pre/post settlement window while
// separating predicted funding, actual funding, cash flow and fees.
func KRAC062KRAClassicC062EventStudy(samples []KRAC062KRAClassicC062Sample, settlementMs, windowMs int64, notionalUSDT float64) (KRAC062KRAClassicC062Result, error) {
	out := KRAC062KRAClassicC062Result{Status: "OK"}
	finite := func(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
	if len(samples) < 2 || settlementMs <= 0 || windowMs <= 0 || notionalUSDT <= 0 || !finite(notionalUSDT) {
		return out, errors.New("invalid event-study bounds")
	}
	var preFirst, preLast, postFirst, postLast float64
	preCount, postCount := 0, 0
	seenPre, seenPost := map[int64]bool{}, map[int64]bool{}
	for _, s := range samples {
		if s.TimeMs <= 0 || !finite(s.Price) || s.Price <= 0 || !finite(s.PredictedRate) || !finite(s.ActualRate) || s.FeeBps < 0 || !finite(s.FeeBps) {
			return out, errors.New("invalid sample")
		}
		if s.TimeMs >= settlementMs-windowMs && s.TimeMs < settlementMs {
			if seenPre[s.TimeMs] {
				return out, errors.New("duplicate pre-settlement timestamp")
			}
			seenPre[s.TimeMs] = true
			if preCount == 0 {
				preFirst = s.Price
			}
			preLast = s.Price
			preCount++
			if s.ActualRate != 0 {
				out.ActualRate = s.ActualRate
			}
			if s.PredictedRate != 0 {
				out.PredictedRate = s.PredictedRate
			}
			out.Fees += s.FeeBps / 10000 * notionalUSDT
		} else if s.TimeMs >= settlementMs && s.TimeMs < settlementMs+windowMs {
			if seenPost[s.TimeMs] {
				return out, errors.New("duplicate post-settlement timestamp")
			}
			seenPost[s.TimeMs] = true
			if postCount == 0 {
				postFirst = s.Price
			}
			postLast = s.Price
			postCount++
			if s.ActualRate != 0 {
				out.ActualRate = s.ActualRate
			}
			if s.PredictedRate != 0 {
				out.PredictedRate = s.PredictedRate
			}
			out.Fees += s.FeeBps / 10000 * notionalUSDT
		}
	}
	if preCount == 0 || postCount == 0 {
		return out, errors.New("insufficient pre/post window evidence")
	}
	out.PreReturn = preLast/preFirst - 1
	out.PostReturn = postLast/postFirst - 1
	out.FundingCashFlow = -out.ActualRate * notionalUSDT
	out.Net = out.PostReturn - out.PreReturn + out.FundingCashFlow/notionalUSDT - out.Fees/notionalUSDT
	if !finite(out.Net) || !finite(out.PreReturn) || !finite(out.PostReturn) || !finite(out.Fees) || !finite(out.FundingCashFlow) {
		return out, errors.New("arithmetic overflow")
	}
	return out, nil
}
