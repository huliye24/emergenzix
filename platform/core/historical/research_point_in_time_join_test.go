package historical

import (
	"testing"
	"time"
)

func TestPointInTimeJoinBasic(t *testing.T) {
	t0 := time.Now()
	decision := t0

	left := []Record[string, int]{{Key: "a", Value: 1, Timestamp: t0.Add(-1 * time.Minute)},
		{Key: "a", Value: 2, Timestamp: t0.Add(-2 * time.Minute)},
		{Key: "b", Value: 3, Timestamp: t0.Add(-3 * time.Minute)}}
	right := []Record[string, string]{{Key: "a", Value: "x", Timestamp: t0.Add(-90 * time.Second)},
		{Key: "a", Value: "y", Timestamp: t0.Add(30 * time.Second)}} // future record

	res, err := PointInTimeJoin(left, right, decision)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Expected: left[0] with right[0], left[1] with right[0]; left[2] has no match.
	if len(res) != 2 {
		t.Fatalf("expected 2 joined records, got %d", len(res))
	}
	// Verify values
	exp := []JoinedRecord[string, int, string]{{Key: "a", Left: 1, Right: "x", Timestamp: left[0].Timestamp},
		{Key: "a", Left: 2, Right: "x", Timestamp: left[1].Timestamp}}
	for i, got := range res {
		if got != exp[i] {
			t.Errorf("record %d mismatch: got %+v, expected %+v", i, got, exp[i])
		}
	}
}

func TestPointInTimeJoinWithDuplicateRight(t *testing.T) {
	t0 := time.Now()
	decision := t0

	left := []Record[string, int]{{Key: "a", Value: 1, Timestamp: t0.Add(-1 * time.Minute)}}
	right := []Record[string, string]{{Key: "a", Value: "x", Timestamp: t0.Add(-90 * time.Second)},
		{Key: "a", Value: "z", Timestamp: t0.Add(-120 * time.Second)}} // older duplicate

	res, err := PointInTimeJoin(left, right, decision)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(res) != 2 {
		t.Fatalf("expected 2 joined records, got %d", len(res))
	}
	// Order preserved by appearance in right slice.
	exp := []JoinedRecord[string, int, string]{{Key: "a", Left: 1, Right: "x", Timestamp: left[0].Timestamp},
		{Key: "a", Left: 1, Right: "z", Timestamp: left[0].Timestamp}}
	for i, got := range res {
		if got != exp[i] {
			t.Errorf("record %d mismatch: got %+v, expected %+v", i, got, exp[i])
		}
	}
}

func TestPointInTimeJoinErrors(t *testing.T) {
	t0 := time.Now()
	decision := t0

	// zero timestamp in left record
	left := []Record[string, int]{{Key: "a", Value: 1, Timestamp: time.Time{}}}
	right := []Record[string, string]{{Key: "a", Value: "x", Timestamp: t0.Add(-1 * time.Minute)}}

	_, err := PointInTimeJoin(left, right, decision)
	if err == nil {
		t.Fatalf("expected error due to zero left timestamp, got nil")
	}

	// zero timestamp in right record
	left = []Record[string, int]{{Key: "a", Value: 1, Timestamp: t0.Add(-1 * time.Minute)}}
	right = []Record[string, string]{{Key: "a", Value: "x", Timestamp: time.Time{}}}
	_, err = PointInTimeJoin(left, right, decision)
	if err == nil {
		t.Fatalf("expected error due to zero right timestamp, got nil")
	}

	// zero decision time
	_, err = PointInTimeJoin(left, right, time.Time{})
	if err == nil {
		t.Fatalf("expected error due to zero decision time, got nil")
	}
}
