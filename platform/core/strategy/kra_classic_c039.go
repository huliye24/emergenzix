package strategy

import "math"

// ProtectiveHedge implements a synthetic protective put scenario.
// It models a European put option used as a downside protection
// instrument applied to an underlying position.
//
// All inputs are expressed in absolute terms: prices in the
// same currency as the underlying, rates as continuously
// compounded annual rates, years as a fraction of a year, and
// volatility as an annualised standard deviation of log returns.
//
// This code is intentionally deterministic and does not depend
// on any external data or network services.  It is suitable for
// offline diagnostic and regression testing.
//
// For accurate results one should compare against a proven
// risk‑management library.  The implementation below is a
// minimal, well‑documented floating‑point model suitable for
// unit testing.
//
// The nominal API mirrors other strategy types in the codebase.

// ProtectiveHedge encapsulates the parameters for a protective
// put option.
type ProtectiveHedge struct {
    // Spot price of the underlying at entry.
    Spot float64
    // Strike price of the put.
    Strike float64
    // Time to maturity in years.
    Years float64
    // Risk‑free rate (annual, continuously compounded).
    RiskFree float64
    // Annualised volatility (standard deviation of log returns).
    Volatility float64
}

// Price returns the Black‑Scholes price of a European put.
//
// The formula used is:
//
//   P = K * exp(-rT) * N(-d2) - S * N(-d1)
// where
//   d1 = (ln(S/K) + (r + 0.5 * σ²) * T) / (σ * sqrt(T))
//   d2 = d1 - σ * sqrt(T)
//   N is the cumulative normal distribution.
//
// When T <= 0 the option has expired and its value is zero.
func (p ProtectiveHedge) Price() float64 {
    S, K, T, r, sigma := p.Spot, p.Strike, p.Years, p.RiskFree, p.Volatility
    if T <= 0 {
        return 0
    }
    d1 := (math.Log(S/K) + (r+0.5*sigma*sigma)*T) / (sigma * math.Sqrt(T))
    d2 := d1 - sigma*math.Sqrt(T)
    return K*math.Exp(-r*T)*normalCDF(-d2) - S*normalCDF(-d1)
}

// Payoff returns the payoff of the protective put at a given
// underlying price at maturity.  It is the max(K - S, 0).
func (p ProtectiveHedge) Payoff(finalSpot float64) float64 {
    if finalSpot >= p.Strike {
        return 0
    }
    return p.Strike - finalSpot
}

// normalCDF evaluates the standard normal cumulative distribution
// function.  It uses the error function for a concise, accurate
// implementation.
func normalCDF(x float64) float64 {
    // 0.5 * (1 + erf(x / sqrt(2))) is the standard normal CDF.
    return 0.5 * (1 + math.Erf(x/math.Sqrt2))
}
