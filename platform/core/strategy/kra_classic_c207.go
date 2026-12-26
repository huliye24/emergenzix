package strategy

import "math"

// RelativePremium computes a normalized measure of option premium relative to
// underlying price, time to maturity, and implied volatility. It returns 0 if
// any entrance parameter is non‑positive to avoid division by zero.
//
// The formula used is:
//   R = |OptionPrice| / (UnderlyingPrice * TimeToMaturity * ImpliedVol)
//
// R > 1 indicates a relatively high premium, while R < 1 indicates a
// relatively low premium.
func RelativePremium(optPrice, up, ttm, iv float64) float64 {
	if up <= 0 || ttm <= 0 || iv <= 0 {
		return 0
	}
	return math.Abs(optPrice) / (up * ttm * iv)
}
