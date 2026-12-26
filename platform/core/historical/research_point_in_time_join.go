package historical

import (
	"errors"
	"time"
)

// Record represents an event with a key, value and a moment in time.
// The type parameter K must be comparable so that it can be used as a map key.
// V is the type of the value.
// All timestamps are expected to be non‑zero; zero values will be reported as an error.
type Record[K comparable, V any] struct {
	Key       K
	Value     V
	Timestamp time.Time
}

// JoinedRecord holds the result of a point‐in‐time join between two records.
// The Timestamp field is copied from the left record.
// Both Left and Right values are retained.
type JoinedRecord[K comparable, V1, V2 any] struct {
	Key       K
	Left      V1
	Right     V2
	Timestamp time.Time
}

// PointInTimeJoin performs a deterministic join of the slices left and right.
// It returns all pairs that share the same Key, where both left and right
// Timestamps are not after the supplied decisionTime.  The function does not
// modify the inputs.
//
// The function rejects slices that contain zero Timestamps or a zero
// decisionTime, and returns a non‑nil error in that case.
func PointInTimeJoin[K comparable, V1, V2 any](
	left []Record[K, V1],
	right []Record[K, V2],
	decisionTime time.Time,
) ([]JoinedRecord[K, V1, V2], error) {
	if decisionTime.IsZero() {
		return nil, errors.New("decisionTime must be non‑zero")
	}

	// Build an index of right records by key.  We keep the slice order so
	// that duplicate keys preserve the input ordering.
	rightMap := make(map[K][]Record[K, V2])
	for _, r := range right {
		if r.Timestamp.IsZero() {
			return nil, errors.New("right record timestamp cannot be zero")
		}
		rightMap[r.Key] = append(rightMap[r.Key], r)
	}

	var res []JoinedRecord[K, V1, V2]
	for _, l := range left {
		if l.Timestamp.IsZero() {
			return nil, errors.New("left record timestamp cannot be zero")
		}
		if l.Timestamp.After(decisionTime) {
			// Source not yet available at decision time.
			continue
		}
		rights, ok := rightMap[l.Key]
		if !ok {
			// No match.
			continue
		}
		for _, r := range rights {
			if r.Timestamp.After(decisionTime) {
				// Future record.
				continue
			}
			res = append(res, JoinedRecord[K, V1, V2]{
				Key:       l.Key,
				Left:      l.Value,
				Right:     r.Value,
				Timestamp: l.Timestamp,
			})
		}
	}
	return res, nil
}
