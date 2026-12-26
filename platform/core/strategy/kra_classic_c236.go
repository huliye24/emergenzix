package strategy

import "time"

// IsWeekend returns true if the provided timestamp falls on a weekend
// (Saturday or Sunday) in UTC.
func IsWeekend(t time.Time) bool {
	wd := t.UTC().Weekday()
	return wd == time.Saturday || wd == time.Sunday
}

// TimeBucketUTC returns an integer [0,23] representing the hour of the
// day in UTC. It uses the UTC representation of the input time.
func TimeBucketUTC(t time.Time) int {
	return t.UTC().Hour()
}

// WeekdayIndex returns the numeric representation of the weekday in UTC
// following time.Weekday semantics: Sunday=0, Monday=1, …, Saturday=6.
func WeekdayIndex(t time.Time) int {
	return int(t.UTC().Weekday())
}

// WithinTradingWindow returns true if the given UTC timestamp falls within
// a typical market trading window (09:30-16:00). The interval is [start, end).
// This helper is illustrative and can be replaced with a market‑specific
// definition.
func WithinTradingWindow(t time.Time) bool {
	h := t.UTC().Hour()
	m := t.UTC().Minute()
	// Start at 09:30 inclusive
	if h < 9 || (h == 9 && m < 30) {
		return false
	}
	// End at 16:00 exclusive
	if h >= 16 {
		return false
	}
	return true
}

// ExampleMetric computes a simple metric that is a function of the
// weekday and the hour of day.  The metric is purely illustrative and may be
// used for hypothesis testing in an offline scenario.
func ExampleMetric(t time.Time) float64 {
	// Weight weekends less heavily.
	weight := 1.0
	if IsWeekend(t) {
		weight = 0.5
	}
	// Normalize hour to 0..23.
	hour := float64(TimeBucketUTC(t))
	// Simple linear combination: weight * (hour/24)
	return weight * (hour / 24.0)
}
