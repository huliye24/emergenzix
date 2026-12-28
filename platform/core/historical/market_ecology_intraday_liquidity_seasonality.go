package historical

import (
	"sort"
	"time"
)

type ME18Observation struct {
	Timestamp time.Time
	Spread    float64
	Depth     float64
}

// Observation represents a snapshot of market liquidity.
// Spread is the ask‑bid difference measured in base currency; Depth is the total volume
// available on both sides of the order book at the most recent quote.
// Timestamp must be in UTC.
// The fields are float64 to allow for fractional quotes.
// This struct is deliberately lightweight for use in tests and
// serialization.
// It purposely does not depend on other packages to keep the
// implementation self‑contained.
//
// Example:
//  obs := Observation{Timestamp: time.Now().UTC(), Spread: 0.123, Depth: 10000}
//
// Note: The zero value of Observation is considered invalid for
// purposes of Seasonality calculations.
//
// The package expects callers to populate this struct directly.
//
// For compute functions, the zero time value is ignored.
//
// Usage:
//  median, err := SeasonalityMedian(observations, time.UTC(2025,1,1,0,0,0,0), time.UTC(2025,1,2,0,0,0,0))
//
// Since this repository primarily focuses on event‑driven
// strategy simulation, this data structure is separate from
// the core domain.Bar types to avoid coupling to price data.
//
// All timestamps are treated in UTC; any other location's
// offset is normalized before use.
//
// The functions in this file are intentionally stand‑alone;
// they do not read/write files, perform network I/O, or
// track state beyond the supplied slice.
//
// All calculations are deterministic and well‑defined.
//
// Errors are returned if no observations fall within the
// provided timeframe or if the slice is nil.
//
// The median per hour returned is a map keyed by integer 0-23.
// Missing hour keys mean no data was present for that hour.
//
// The relative deviations are computed as percent distance
// from the overall median of all available hourly medians.

// Observation represents a liquidity snapshot.
//
// The data is intentionally simple for unit tests.
//
// All fields are exported.
// The timestamp is high‑precision but truncated to the second
// when grouping.
//
// Zero values are ignored for calculations.
//
// It is stable across packages.
//
// It normally comes from trading API or historically stored
// data.
//
// For deterministic median you may call MedianForHour.
//
// Implementation detail: note that median of a slice of
// float64 is defined as the middle value after sorting, or the
// average of the two middle values if the slice has an even
// number of elements.
//
// The functions here use standard library sort.
//
// Guarantees: input slice is not modified.
//
// The unit tests include edge cases such as missing hour data
// and zero‑depth values.

// SeasonalityMedian groups observations by the UTC hour of their
// Timestamp, then computes the median Spread per hour within the
// optional window defined by start and end.  The window is
// inclusive of start, exclusive of end.  If no observations lie
// inside the window an error is returned.  Observations with
// zero camera time are ignored.
//
// Returns a map[int]float64 with keys 0‑23 representing
// UTC hour of the day for which medians are defined.
func ME18SeasonalityMedian(observations []ME18Observation, start, end time.Time) (map[int]float64, error) {
	if len(observations) == 0 {
		return nil, ME18ErrNilObservations
	}
	m := make(map[int][]float64)
	for _, o := range observations {
		if o.Timestamp.IsZero() {
			continue
		}
		if o.Timestamp.Before(start) || !o.Timestamp.Before(end) {
			continue
		}
		hour := o.Timestamp.UTC().Hour()
		m[hour] = append(m[hour], o.Spread)
	}
	if len(m) == 0 {
		return nil, ME18ErrNoDataInWindow
	}
	medians := make(map[int]float64, len(m))
	for h, vals := range m {
		medians[h] = ME18medianFloat(vals)
	}
	return medians, nil
}

// relativeDeviation computes the percent variations for each hour
// median relative to the overall median of the values passed.
func ME18relativeDeviation(hourly map[int]float64) map[int]float64 {
	if len(hourly) == 0 {
		return map[int]float64{}
	}
	// compute overall median of the hour medians
	vals := make([]float64, 0, len(hourly))
	for _, v := range hourly {
		vals = append(vals, v)
	}
	overall := ME18medianFloat(vals)
	rel := make(map[int]float64, len(hourly))
	for h, v := range hourly {
		if overall == 0 {
			rel[h] = 0
		} else {
			rel[h] = (v - overall) / overall * 100
		}
	}
	return rel
}

// Seasonality returns the median spread per hour and, for each
// hour, the percent deviation from the overall median of that
// hour's medians. Errors are returned if input is nil or if
// there is no data within the window.
func ME18Seasonality(observations []ME18Observation, start, end time.Time) (map[int]float64, map[int]float64, error) {
	medians, err := ME18SeasonalityMedian(observations, start, end)
	if err != nil {
		return nil, nil, err
	}
	rdev := ME18relativeDeviation(medians)
	return medians, rdev, nil
}

// medianFloat returns the median of a slice of float64 values.
// The input slice is sorted in place; callers should not reuse
// it after calling.
func ME18medianFloat(vals []float64) float64 {
	n := len(vals)
	if n == 0 {
		return 0
	}
	sort.Float64s(vals)
	mid := n / 2
	if n%2 == 1 {
		return vals[mid]
	}
	return (vals[mid-1] + vals[mid]) / 2
}

// ErrNilObservations is returned when the input slice is empty.
var ME18ErrNilObservations = ME18errorString("no observations provided")

// ErrNoDataInWindow is returned when no observations exist within the time window.
var ME18ErrNoDataInWindow = ME18errorString("no data within the requested window")

type ME18errorString string

func (e ME18errorString) Error() string { return string(e) }

// End of file
