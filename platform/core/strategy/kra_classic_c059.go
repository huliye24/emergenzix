package strategy

import (
	"errors"
	"math"
)

type KRAC059KRAClassicC059Result struct {
	TerminalPrice   float64
	CollarPayoff    float64
	SinglePutPayoff float64
	CollarNet       float64
	SinglePutNet    float64
	CappedUpside    float64
	ProtectedFloor  float64
	Status          string
}

// KRAClassicC059Collar compares a limited-upside / limited-loss collar with a
// same-cost single protective put baseline (C39).
func KRAC059KRAClassicC059Collar(spot, lower, upper, putPremium, callPremium, singlePutPremium, terminal float64) (KRAC059KRAClassicC059Result, error) {
	out := KRAC059KRAClassicC059Result{Status: "OK"}
	finite := func(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
	if spot <= 0 || lower <= 0 || upper <= lower || putPremium < 0 || callPremium < 0 || singlePutPremium < 0 ||
		terminal <= 0 || !finite(spot) || !finite(lower) || !finite(upper) || !finite(putPremium) ||
		!finite(callPremium) || !finite(singlePutPremium) || !finite(terminal) {
		return out, errors.New("invalid collar inputs")
	}
	capped := math.Min(math.Max(terminal, lower), upper)
	out.TerminalPrice = terminal
	out.CollarPayoff = capped - spot
	out.SinglePutPayoff = math.Max(terminal, lower) - spot
	// Net premium cost: buy put, sell call.
	out.CollarNet = (capped - spot) - putPremium + callPremium
	out.SinglePutNet = (math.Max(terminal, lower) - spot) - singlePutPremium
	out.CappedUpside = upper - spot - putPremium + callPremium
	out.ProtectedFloor = lower - spot - putPremium + callPremium
	if !finite(out.CollarNet) || !finite(out.SinglePutNet) || !finite(out.CappedUpside) || !finite(out.ProtectedFloor) {
		return out, errors.New("arithmetic overflow")
	}
	return out, nil
}
