package strategy

import (
	"fmt"
	"time"
)

// FrameDuration maps supported frame identifiers to their real durations.
// The keys use UTC ticker notation: 5m, 15m, 4h, 1d.
var FrameDuration = map[string]time.Duration{
	"5m":  5 * time.Minute,
	"15m": 15 * time.Minute,
	"4h":  4 * time.Hour,
	"1d":  24 * time.Hour,
}

// AlignToParentBar calculates the UTC parent bar end time for a given receipt
// timestamp and frame. The returned time is in UTC.
//
// If the frame string is not recognised, an error is returned.
func AlignToParentBar(frame string, recv time.Time) (time.Time, error) {
	dur, ok := FrameDuration[frame]
	if !ok {
		return time.Time{}, fmt.Errorf("unknown frame: %s", frame)
	}
	// Normalize to UTC
	utc := recv.UTC()
	// Floor to the start of the bar
	barStart := utc.Truncate(dur)
	// The parent bar end is one period after the start
	barEnd := barStart.Add(dur)
	return barEnd, nil
}

// ParentBarStart returns the start of the parent bar for the given receipt
// timestamp and frame.
func ParentBarStart(frame string, recv time.Time) (time.Time, error) {
	dur, ok := FrameDuration[frame]
	if !ok {
		return time.Time{}, fmt.Errorf("unknown frame: %s", frame)
	}
	utc := recv.UTC()
	return utc.Truncate(dur), nil
}
