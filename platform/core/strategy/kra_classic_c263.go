package strategy

// CreditSpread represents a limited‑risk bull credit spread consisting
// of a short call at StrikeShort and a long call at StrikeLong. Both legs
// expire on the same date.
//
// The spread is a classic “bull credit spread” (also known as a
// “call debit spread” but in this repo we refer to it consistently as
// a credit spread with an upward‑slanted payoff).
// The struct does not depend on any external services; it is a clean,
// deterministic calculation that can be used for offline testing and
// diagnostics.
//
// The normalised payoff is expressed per underlying share.
//
// All amounts are in the same currency; they represent absolute
// values, not percentages.
//
// The interface is intentionally minimal.
//
// Example:
//  spd := CreditSpread{
//      StrikeShort: 100,
//      StrikeLong:  110,
//      PremiumShort: 5.0,
//      PremiumLong:  3.0,
//  }
//  fmt.Println(spd.NetCredit())   // 2.0
//  fmt.Println(spd.MaxLoss())     // 8.0
//  fmt.Println(spd.PayoffAt(105)) // -5.0
//  fmt.Println(spd.NetAtExpiry(105)) // -3.0

import (
	"errors"
)

// CreditSpread defines the parameters of a bull credit spread.
// The package uses floats for simplicity; callers should ensure
// consistent precision.

type CreditSpread struct {
	StrikeShort  float64
	StrikeLong   float64
	PremiumShort float64
	PremiumLong  float64
}

// NewCreditSpread creates a spread and validates that StrikeShort < StrikeLong.
func NewCreditSpread(strikeShort, strikeLong, premiumShort, premiumLong float64) (*CreditSpread, error) {
	if strikeShort >= strikeLong {
		return nil, errors.New("StrikeShort must be less than StrikeLong for a bull credit spread")
	}
	return &CreditSpread{
		StrikeShort:  strikeShort,
		StrikeLong:   strikeLong,
		PremiumShort: premiumShort,
		PremiumLong:  premiumLong,
	}, nil
}

// NetCredit is the upfront premium received (short call premium minus
// long call premium). A positive value indicates a credit.
func (c *CreditSpread) NetCredit() float64 {
	return c.PremiumShort - c.PremiumLong
}

// MaxLoss returns the absolute maximum loss per share. It is (K2-K1) - NetCredit.
func (c *CreditSpread) MaxLoss() float64 {
	return c.StrikeLong - c.StrikeShort - c.NetCredit()
}

// PayoffAt returns the gross payoff per share of the spread at expiry
// given the underlying price S. The calculation is:
//   Payoff = max(S-StrikeLong,0) - max(S-StrikeShort,0)
// This returns a negative value for losses.
func (c *CreditSpread) PayoffAt(s float64) float64 {
	var payoffShort float64
	if s > c.StrikeShort {
		payoffShort = s - c.StrikeShort
	}
	var payoffLong float64
	if s > c.StrikeLong {
		payoffLong = s - c.StrikeLong
	}
	return payoffLong - payoffShort
}

// NetAtExpiry returns the net result per share after adding the NetCredit
// to the gross payoff.
func (c *CreditSpread) NetAtExpiry(s float64) float64 {
	return c.NetCredit() + c.PayoffAt(s)
}
