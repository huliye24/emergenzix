package strategy

import (
	"fmt"
	"sort"
	"time"
)

// Quote represents a market quote for a single options leg.
// It is minimal for the purposes of the anomaly detector.
type Quote struct {
	// Expiry is the expiration datetime for the options contract.
	Expiry time.Time
	// Strike is the strike price of the option.
	Strike float64
	// IsCall indicates if this is a call (true) or put (false).
	IsCall bool
	// Price is the mid price of the option.
	Price float64
	// Updated is the timestamp when this quote was last updated.
	Updated time.Time
}

// anomaly represents a tolerance violation detected during analysis.
// We keep it simple; real users can map to richer types.
type anomaly struct {
	Expiry time.Time
	Kind   string
	Detail string
}

// DetectAnomalies scans the provided quotes for monotonic price patterns per
// maturity date and whether quotes are stale. It returns a slice of human
// readable messages identifying the detected anomalies.
//
// Parameters:
//   quotes: slice of market quotes.
//   now: reference timestamp to evaluate staleness.
//   staleDuration: any quote older than now - staleDuration is discarded.
func DetectAnomalies(quotes []Quote, now time.Time, staleDuration time.Duration) []string {
	// Filter stale quotes.
	fresh := make([]Quote, 0, len(quotes))
	for _, q := range quotes {
		if now.Sub(q.Updated) <= staleDuration {
			fresh = append(fresh, q)
		}
	}

	// Group quotes by expiry.
	grouped := make(map[time.Time][]Quote)
	for _, q := range fresh {
		k := q.Expiry
		grouped[k] = append(grouped[k], q)
	}

	var res []string
	for exp, qs := range grouped {
		// Separate calls and puts.
		calls := make([]Quote, 0, len(qs))
		puts := make([]Quote, 0, len(qs))
		for _, q := range qs {
			if q.IsCall {
				calls = append(calls, q)
			} else {
				puts = append(puts, q)
			}
		}
		// Check calls.
		if len(calls) > 1 {
			sort.Slice(calls, func(i, j int) bool { return calls[i].Strike < calls[j].Strike })
			for i := 1; i < len(calls); i++ {
				if calls[i].Price < calls[i-1].Price {
					res = append(res, fmt.Sprintf("Anomaly: same expiry %v call strike %v price %v < previous %v", exp, calls[i].Strike, calls[i].Price, calls[i-1].Price))
					break
				}
			}
		}
		// Check puts.
		if len(puts) > 1 {
			sort.Slice(puts, func(i, j int) bool { return puts[i].Strike < puts[j].Strike })
			for i := 1; i < len(puts); i++ {
				if puts[i].Price > puts[i-1].Price {
					res = append(res, fmt.Sprintf("Anomaly: same expiry %v put strike %v price %v > previous %v", exp, puts[i].Strike, puts[i].Price, puts[i-1].Price))
					break
				}
			}
		}
	}
	return res
}
