package historical

import (
	"time"
)

// Quote represents a single snapshot of a market quote at a venue.
// It contains the venue location, the bid/ask price and a time stamp.
// The struct is designed to be minimal but fully typed.
// All fields are exported.
// Users should create a slice of Quote representing all venues they wish
// to compare at a single reporting point.
// The plan is to feed this slice into CalculateVenueDislocation.
//
// The Quote is deliberately built without any method; behaviour such as
// price conversion is handled by the calculation function.
// Example usage:
//   quotes := []Quote{q1, q2}
//   results := CalculateVenueDislocation(quotes, 5*time.Second, 30*time.Minute, time.Now())
//
// The function returns an array of DislocationResult.

// Quote struct is intentionally minimal to support the tests.
type ME26Quote struct {
	Venue              string
	Time               time.Time
	Bid                float64
	Ask                float64
	Symbol             string
	ContractType       string
	SettlementCurrency string
	PriceConvVer       int
}

// DislocationResult describes the relationship between a pair of quotes
// from two venues at a single point in time.
// Category can be "SYNC", "ASYNC", or "UNKNOWN" to classify the deal.
// MidPriceA and MidPriceB are (Bid+Ask)/2 for each venue.
// PriceDiff is the absolute difference between the two mid‑prices.
type ME26DislocationResult struct {
	VenueA    string
	VenueB    string
	TimeA     time.Time
	TimeB     time.Time
	MidPriceA float64
	MidPriceB float64
	PriceDiff float64
	Category  string
}

// CalculateVenueDislocation takes a slice of Quote and computes pairwise
// dislocations respecting the following parameters:
//   - freezeDuration: maximum time delta allowed between timestamps to be
//     considered *SYNC*.
//   - maxQuoteAge:     maximum age a quote may be relative to referenceTime.
//   - referenceTime:   base time for age checks; if zero time.Now() is used.
func ME26CalculateVenueDislocation(quotes []ME26Quote, freezeDuration, maxQuoteAge time.Duration, referenceTime time.Time) []ME26DislocationResult {
	if len(quotes) < 2 {
		return nil
	}

	// Validate that all quotes share the same key identifiers.
	ref := quotes[0]
	for _, q := range quotes[1:] {
		if q.Symbol != ref.Symbol ||
			q.ContractType != ref.ContractType ||
			q.SettlementCurrency != ref.SettlementCurrency ||
			q.PriceConvVer != ref.PriceConvVer {
			return []ME26DislocationResult{{Category: "UNKNOWN"}}
		}
	}

	if referenceTime.IsZero() {
		referenceTime = time.Now()
	}

	results := make([]ME26DislocationResult, 0, len(quotes)*(len(quotes)-1)/2)

	for i := 0; i < len(quotes); i++ {
		for j := i + 1; j < len(quotes); j++ {
			qA := quotes[i]
			qB := quotes[j]

			// Stale quote check
			if referenceTime.Sub(qA.Time) > maxQuoteAge || referenceTime.Sub(qB.Time) > maxQuoteAge {
				results = append(results, ME26DislocationResult{VenueA: qA.Venue, VenueB: qB.Venue, TimeA: qA.Time, TimeB: qB.Time, Category: "UNKNOWN"})
				continue
			}

			dt := qA.Time.Sub(qB.Time)
			if dt < 0 {
				dt = -dt
			}

			if dt > freezeDuration {
				results = append(results, ME26DislocationResult{VenueA: qA.Venue, VenueB: qB.Venue, TimeA: qA.Time, TimeB: qB.Time, Category: "ASYNC"})
				continue
			}

			midA := (qA.Bid + qA.Ask) / 2
			midB := (qB.Bid + qB.Ask) / 2

			diff := midA - midB
			if diff < 0 {
				diff = -diff
			}

			results = append(results, ME26DislocationResult{VenueA: qA.Venue, VenueB: qB.Venue, TimeA: qA.Time, TimeB: qB.Time, MidPriceA: midA, MidPriceB: midB, PriceDiff: diff, Category: "SYNC"})
		}
	}

	return results
}
