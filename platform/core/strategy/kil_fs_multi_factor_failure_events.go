package strategy

import (
	"errors"
	"sort"
	"time"
)

// KILFS08Status indicates event outcome.
// Success: non‑failure, Failure: error condition, Unknown: missing or ambiguous.
// The zero value is Success.
type KILFS08Status int

const (
	KILFS08StatusSuccess KILFS08Status = iota
	KILFS08StatusFailure
	KILFS08StatusUnknown
)

// FactorFailure represents a failure observation for a factor at a given instant.
// The struct is immutable after creation.
type KILFS08FactorFailure struct {
	Timestamp     time.Time
	Factor        string
	KILFS08Status KILFS08Status
}

// Cluster aggregates contiguous timestamps where at least `threshold` failures
// occur among all observed factors. Lower bound counts only known failures; upper
// bound includes unknowns (missing factors).
// Length equals number of timestamps in the cluster.
// Start and End are inclusive.
type KILFS08Cluster struct {
	Start  time.Time
	End    time.Time
	Length int
	Lower  int
	Upper  int
}

var KILFS08errDuplicateEvent = errors.New("duplicate event for factor at timestamp")
var KILFS08errFutureEvent = errors.New("event timestamp in the future")
var KILFS08errInvalidThreshold = errors.New("threshold exceeds number of factors")

// validateEvents checks for duplicate factor events at the same timestamp and
// that all timestamps are not in the future.
// It also normalizes the order to be deterministic.
func KILFS08validateEvents(evts []KILFS08FactorFailure) ([]KILFS08FactorFailure, error) {
	if len(evts) == 0 {
		return evts, nil
	}

	// Sort to have deterministic ordering: timestamp, factor
	sort.Slice(evts, func(i, j int) bool {
		if evts[i].Timestamp.Equal(evts[j].Timestamp) {
			return evts[i].Factor < evts[j].Factor
		}
		return evts[i].Timestamp.Before(evts[j].Timestamp)
	})

	// Detect duplicates and future timestamps
	seen := map[time.Time]map[string]bool{}
	now := time.Now()
	for _, e := range evts {
		if e.Timestamp.After(now) {
			return nil, KILFS08errFutureEvent
		}
		if _, ok := seen[e.Timestamp]; !ok {
			seen[e.Timestamp] = map[string]bool{}
		}
		if seen[e.Timestamp][e.Factor] {
			return nil, KILFS08errDuplicateEvent
		}
		seen[e.Timestamp][e.Factor] = true
	}
	return evts, nil
}

// analyzeFailureClusters performs the core calculation described in the task.
// `threshold` is the minimum number of failures required at a timestamp to
// consider a cluster point. The function deduces the set of all factors from
// the events. Unknown events are derived when a factor is not present at a
// timestamp.
func KILFS08analyzeFailureClusters(evts []KILFS08FactorFailure, threshold int) ([]KILFS08Cluster, error) {
	evts, err := KILFS08validateEvents(evts)
	if err != nil {
		return nil, err
	}
	if len(evts) == 0 {
		return []KILFS08Cluster{}, nil
	}

	// Build factor set across all events
	factorSet := map[string]struct{}{}
	for _, e := range evts {
		factorSet[e.Factor] = struct{}{}
	}
	nFactors := len(factorSet)
	if threshold > nFactors {
		return nil, KILFS08errInvalidThreshold
	}

	// Group by timestamp
	tsMap := map[time.Time]map[string]KILFS08Status{}
	for _, e := range evts {
		if _, ok := tsMap[e.Timestamp]; !ok {
			tsMap[e.Timestamp] = map[string]KILFS08Status{}
		}
		tsMap[e.Timestamp][e.Factor] = e.KILFS08Status
	}

	// Sort timestamps
	timestamps := make([]time.Time, 0, len(tsMap))
	for t := range tsMap {
		timestamps = append(timestamps, t)
	}
	sort.Slice(timestamps, func(i, j int) bool { return timestamps[i].Before(timestamps[j]) })

	clusters := []KILFS08Cluster{}
	var cur *KILFS08Cluster
	for _, t := range timestamps {
		per := tsMap[t]
		fail := 0
		known := len(per)
		for _, st := range per {
			if st == KILFS08StatusFailure {
				fail++
			}
		}
		unknown := nFactors - known
		lower := fail
		upper := fail + unknown
		if lower >= threshold {
			if cur == nil {
				start := t
				cur = &KILFS08Cluster{Start: start, End: t, Lower: lower, Upper: upper, Length: 1}
			} else {
				cur.End = t
				cur.Length++
				// Merge bounds
				if lower > cur.Lower {
					cur.Lower = lower
				}
				if upper > cur.Upper {
					cur.Upper = upper
				}
			}
		} else {
			if cur != nil {
				clusters = append(clusters, *cur)
				cur = nil
			}
		}
	}
	if cur != nil {
		clusters = append(clusters, *cur)
	}
	return clusters, nil
}

// Public API: CountKFailureClusters returns the number of clusters satisfying the threshold.
// It accepts a slice of raw events and a desired threshold.
func KILFS08CountKFailureClusters(evts []KILFS08FactorFailure, threshold int) (int, error) {
	clusters, err := KILFS08analyzeFailureClusters(evts, threshold)
	if err != nil {
		return 0, err
	}
	return len(clusters), nil
}

// Public API: GenerateClusterStats returns detailed cluster statistics.
// It returns a slice of Cluster and any error encountered.
func KILFS08GenerateClusterStats(evts []KILFS08FactorFailure, threshold int) ([]KILFS08Cluster, error) {
	return KILFS08analyzeFailureClusters(evts, threshold)
}
