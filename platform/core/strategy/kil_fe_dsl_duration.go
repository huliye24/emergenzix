package strategy

import (
	"errors"
	"strconv"
	"strings"
	"time"
)

type KILFEDSLDuration struct {
	d time.Duration
}

func (d KILFEDSLDuration) Duration() time.Duration { return d.d }
func (d KILFEDSLDuration) Milliseconds() int64     { return int64(d.d / time.Millisecond) }

// ParseDuration parses a token like "4h", "60s", "1000ms", "2d" into
// a KILFEDSLDuration. It accepts only the units ms, s, m, h, d.
//
// It returns an error if token is empty, contains an invalid unit,
// or yields a non‑positive duration.
func ParseDuration(token string) (KILFEDSLDuration, error) {
	if token == "" {
		return KILFEDSLDuration{}, errors.New("empty token")
	}

	// Handle days which time.ParseDuration does not support
	if strings.HasSuffix(token, "d") {
		num := token[:len(token)-1]
		n, err := strconv.ParseInt(num, 10, 64)
		if err != nil {
			return KILFEDSLDuration{}, err
		}
		// Calculate duration in nanoseconds and check overflow
		dur := time.Hour * 24 * time.Duration(n)
		if dur <= 0 {
			return KILFEDSLDuration{}, errors.New("duration must be > 0")
		}
		return KILFEDSLDuration{dur}, nil
	}

	dur, err := time.ParseDuration(token)
	if err != nil {
		return KILFEDSLDuration{}, err
	}
	if dur <= 0 {
		return KILFEDSLDuration{}, errors.New("duration must be > 0")
	}
	return KILFEDSLDuration{dur}, nil
}

// BarCountFromLookback returns how many bars fit into lookback
// using the given grid period. grid must be > 0.
// The function returns an error if grid <= 0.
func BarCountFromLookback(grid time.Duration, lookback KILFEDSLDuration) (int, error) {
	if grid <= 0 {
		return 0, errors.New("grid period must be greater than zero")
	}
	if lookback.Duration() <= 0 {
		return 0, nil
	}
	bar := int(lookback.Duration() / grid)
	return bar, nil
}

// Durations returns the underlying time.Duration.
func (d KILFEDSLDuration) Durations() time.Duration { return d.Duration() }
