package strategy

import (
	"math"
	"time"
)

// WeeklyMultiplier returns a multiplicative factor based on the day of the week.
// Monday and Wednesday get a boost of 1.2, Friday gets a penalty of 0.8.
// All other days return 1.0.
func T900x326WeeklyMultiplier(tsMs int64) float64 {
	if tsMs <= 0 {
		return 1.0
	}
	t := time.UnixMilli(tsMs).UTC()
	wd := t.Weekday()
	if wd == time.Monday || wd == time.Wednesday {
		return 1.2
	}
	if wd == time.Friday {
		return 0.8
	}
	return 1.0
}

// MonthlyMultiplier returns a factor based on the calendar month.
// January and December are considered peak months with 1.3.
// July and August are off‑season with 0.9.
// All other months return 1.0.
func T900x326MonthlyMultiplier(tsMs int64) float64 {
	if tsMs <= 0 {
		return 1.0
	}
	t := time.UnixMilli(tsMs).UTC()
	month := t.Month()
	if month == time.January || month == time.December {
		return 1.3
	}
	if month == time.July || month == time.August {
		return 0.9
	}
	return 1.0
}

// UTCHourMultiplier returns a factor based on UTC hour of day.
// 00:00-06:00 and 18:00-23:00 are low activity with 0.85.
// 12:00-14:00 is peak with 1.15.
// All other hours return 1.0.
func T900x326UTCHourMultiplier(tsMs int64) float64 {
	if tsMs <= 0 {
		return 1.0
	}
	t := time.UnixMilli(tsMs).UTC()
	hour := t.Hour()
	if hour >= 0 && hour <= 6 {
		return 0.85
	}
	if hour >= 18 && hour <= 23 {
		return 0.85
	}
	if hour >= 12 && hour <= 14 {
		return 1.15
	}
	return 1.0
}

// TotalSeasonalFactor combines the three multipliers multiplicatively.
func T900x326TotalSeasonalFactor(tsMs int64) float64 {
	factor := T900x326WeeklyMultiplier(tsMs) * T900x326MonthlyMultiplier(tsMs) * T900x326UTCHourMultiplier(tsMs)
	// Round to 3 decimal places to avoid floating point representation differences.
	return math.Round(factor*1000) / 1000
}
