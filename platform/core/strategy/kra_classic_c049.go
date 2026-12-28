package strategy

import "time"

// C049Snapshot represents a snapshot of the order book at a single point in time.
// All time values are absolute; the struct holds only the bid and ask prices
// and the timestamp.
// The name is derived from the card ID C049, keeping naming consistent with other
// strategy files.
//
// The struct is immutable – its fields are exported but not intended to be
// altered after construction. The tests create new instances rather than
// modifying an existing one.
//
// NOTE: this file focuses on offline diagnostics. No order book or market
// adapters are referenced.

type C049Snapshot struct {
    Time time.Time
    Bid  float64
    Ask  float64
}

// Spread returns the bid‑ask spread for the snapshot. It does not perform
// any validation – callers are responsible for ensuring Ask>=Bid.
func (s C049Snapshot) Spread() float64 {
    return s.Ask - s.Bid
}

// C049Analysis aggregates widening and recovery occurrences. Each field is a
// slice of timestamps for the start and end of a spread widening event.
// The lengths of WidenTimes and RecoveryTimes should match when recovery
// occurs; missing a recovery yields unequal lengths.
// Elements are appended in chronological order.

type C049Analysis struct {
    WidenTimes    []time.Time
    RecoveryTimes []time.Time
}

// DetectWidenAndRecover walks through the snapshot slice and identifies
// periods where the spread exceeds the provided threshold. The function
// records the timestamp when the spread first goes above the threshold (the
// widening start) and when it subsequently falls below or equal to the
// threshold and remains below until the next widening or the end of the data.
// It does not look ahead; a separate widening must finish (experience a
// recovery) before a new widening can be registered.
//
// If the final snapshot remains above the threshold the recovery is not
// recorded.
func DetectWidenAndRecover(snaps []C049Snapshot, threshold float64) C049Analysis {
    var res C049Analysis
    widening := false
    var widenStart time.Time
    var recoveryCandidate time.Time

    for _, s := range snaps {
        if s.Spread() > threshold {
            if widening && !recoveryCandidate.IsZero() {
                res.RecoveryTimes = append(res.RecoveryTimes, recoveryCandidate)
                widening = false
            }
            if !widening {
                widening = true
                widenStart = s.Time
                res.WidenTimes = append(res.WidenTimes, widenStart)
                recoveryCandidate = time.Time{}
            }
        } else {
            if widening {
                recoveryCandidate = s.Time
            }
        }
    }
    if widening && !recoveryCandidate.IsZero() {
        res.RecoveryTimes = append(res.RecoveryTimes, recoveryCandidate)
    }
    return res
}

// RecoveryDurations returns a slice of time.Duration representing how long
// each widening lasted before recovery. The slice length equals the number
// of recoveries; if a widening never recovered a zero duration is not
// appended.
func RecoveryDurations(analysis C049Analysis) []time.Duration {
    var durs []time.Duration
    for i := 0; i < len(analysis.RecoveryTimes); i++ {
        if i < len(analysis.WidenTimes) {
            dur := analysis.RecoveryTimes[i].Sub(analysis.WidenTimes[i])
            durs = append(durs, dur)
        }
    }
    return durs
}

// MaxRecoveryDuration reports the longest recovery duration among all
// recorded recoveries. If no recoveries were observed, zero is returned.
func MaxRecoveryDuration(analysis C049Analysis) time.Duration {
    var max time.Duration
    durs := RecoveryDurations(analysis)
    for _, d := range durs {
        if d > max {
            max = d
        }
    }
    return max
}

// MaxSpread calculates the maximum spread observed in the slice of
// snapshots. If the slice is empty, zero is returned.
func MaxSpread(snaps []C049Snapshot) float64 {
    var max float64
    for _, s := range snaps {
        if sp := s.Spread(); sp > max {
            max = sp
        }
    }
    return max
}

// SpreadHistogram records how many snapshots fall into each spread bucket.
// The bucket size defaults to 0.1 if zero is supplied.
func SpreadHistogram(snaps []C049Snapshot, bucketSize float64) map[float64]int {
    if bucketSize <= 0 {
        bucketSize = 0.1
    }
    hist := make(map[float64]int)
    for _, s := range snaps {
        sp := s.Spread()
        key := float64(int(sp/bucketSize)) * bucketSize
        hist[key]++
    }
    return hist
}
