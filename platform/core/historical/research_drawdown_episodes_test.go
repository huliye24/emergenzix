package historical

import (
	"math"
	"testing"
)

type T900x163episodeExpected struct {
	PeakIndex          int
	PeakTime           int64
	PeakValue          float64
	TroughIndex        int
	TroughTime         int64
	TroughValue        float64
	RecoveryIndex      *int
	RecoveryTime       *int64
	RecoveryValue      *float64
	Depth              float64
	UnderwaterDuration int64
}

func T900x163checkEpisode(t *testing.T, got T900x163DrawdownEpisode, want T900x163episodeExpected) {
	if got.PeakIndex != want.PeakIndex || got.PeakTime != want.PeakTime || got.PeakValue != want.PeakValue ||
		got.TroughIndex != want.TroughIndex || got.TroughTime != want.TroughTime || got.TroughValue != want.TroughValue ||
		got.Depth != want.Depth || got.UnderwaterDuration != want.UnderwaterDuration {
		t.Errorf("ep fields mismatch\n got %+v\n want %+v", got, want)
	}
	ptrCmp := func(a, b *int, name string) {
		if a == nil && b == nil {
			return
		}
		if a == nil || b == nil {
			t.Errorf("%s mismatch, got %v, want %v", name, a, b)
			return
		}
		if *a != *b {
			t.Errorf("%s mismatch: got %d, want %d", name, *a, *b)
		}
	}
	ptrCmpInt := func(a, b *int64, name string) {
		if a == nil && b == nil {
			return
		}
		if a == nil || b == nil {
			t.Errorf("%s mismatch, got %v, want %v", name, a, b)
			return
		}
		if *a != *b {
			t.Errorf("%s mismatch: got %d, want %d", name, *a, *b)
		}
	}
	ptrCmpFloat := func(a, b *float64, name string) {
		if a == nil && b == nil {
			return
		}
		if a == nil || b == nil {
			t.Errorf("%s mismatch, got %v, want %v", name, a, b)
			return
		}
		if *a != *b {
			t.Errorf("%s mismatch: got %f, want %f", name, *a, *b)
		}
	}

	ptrCmp(got.RecoveryIndex, want.RecoveryIndex, "RecoveryIndex")
	ptrCmpInt(got.RecoveryTime, want.RecoveryTime, "RecoveryTime")
	ptrCmpFloat(got.RecoveryValue, want.RecoveryValue, "RecoveryValue")
}

func TestT900x163AnalyzeDrawdownEpisodes(t *testing.T) {
	t.Run("NoEpisodes", func(t *testing.T) {
		times := []int64{0, 1, 2}
		vals := []float64{1, 2, 3}
		res, err := T900x163AnalyzeDrawdownEpisodes(times, vals)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res.MaxDepth != 0 {
			t.Errorf("expected MaxDepth 0, got %f", res.MaxDepth)
		}
		if len(res.Episodes) != 0 {
			t.Errorf("expected no episodes, got %d", len(res.Episodes))
		}
	})

	t.Run("EqualPeaks", func(t *testing.T) {
		times := []int64{0, 1, 2}
		vals := []float64{3, 3, 3}
		res, err := T900x163AnalyzeDrawdownEpisodes(times, vals)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(res.Episodes) != 0 {
			t.Errorf("expected no episodes, got %d", len(res.Episodes))
		}
	})

	t.Run("FullRecovery", func(t *testing.T) {
		times := []int64{0, 1, 2, 3, 4}
		vals := []float64{5, 4, 3, 4, 5}
		res, err := T900x163AnalyzeDrawdownEpisodes(times, vals)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(res.Episodes) != 1 {
			t.Fatalf("expected 1 episode got %d", len(res.Episodes))
		}
		ep := res.Episodes[0]
		if res.MaxDepth != 0.4 {
			t.Errorf("expected MaxDepth 0.4 got %f", res.MaxDepth)
		}
		want := T900x163episodeExpected{
			PeakIndex:          0,
			PeakTime:           0,
			PeakValue:          5,
			TroughIndex:        2,
			TroughTime:         2,
			TroughValue:        3,
			Depth:              0.4,
			UnderwaterDuration: 4,
		}
		idx := 4
		tt := times[idx]
		vv := vals[idx]
		want.RecoveryIndex = &idx
		want.RecoveryTime = &tt
		want.RecoveryValue = &vv
		T900x163checkEpisode(t, ep, want)
	})

	t.Run("MultipleEpisodes", func(t *testing.T) {
		times := []int64{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}
		vals := []float64{10, 9, 8, 7, 6, 5, 10, 9, 8, 7}
		res, err := T900x163AnalyzeDrawdownEpisodes(times, vals)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(res.Episodes) != 2 {
			t.Fatalf("expected 2 episodes, got %d", len(res.Episodes))
		}
		if res.MaxDepth != 0.5 {
			t.Fatalf("expected MaxDepth 0.5 got %f", res.MaxDepth)
		}
		ep1 := res.Episodes[0]
		want1 := T900x163episodeExpected{
			PeakIndex:          0,
			PeakTime:           0,
			PeakValue:          10,
			TroughIndex:        5,
			TroughTime:         5,
			TroughValue:        5,
			Depth:              0.5,
			UnderwaterDuration: 6,
		}
		idx1 := 6
		tt1 := times[idx1]
		vv1 := vals[idx1]
		want1.RecoveryIndex = &idx1
		want1.RecoveryTime = &tt1
		want1.RecoveryValue = &vv1
		T900x163checkEpisode(t, ep1, want1)

		ep2 := res.Episodes[1]
		want2 := T900x163episodeExpected{
			PeakIndex:          6,
			PeakTime:           6,
			PeakValue:          10,
			TroughIndex:        9,
			TroughTime:         9,
			TroughValue:        7,
			Depth:              0.3,
			UnderwaterDuration: 3,
		}
		T900x163checkEpisode(t, ep2, want2)
	})

	t.Run("DeepestVsLongest", func(t *testing.T) {
		times := []int64{0, 1, 2, 3, 4, 5, 6, 7, 8}
		vals := []float64{10, 5, 4, 4, 5, 10, 9, 8, 9}
		res, err := T900x163AnalyzeDrawdownEpisodes(times, vals)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(res.Episodes) != 2 {
			t.Fatalf("expected 2 episodes got %d", len(res.Episodes))
		}
		if res.MaxDepth != 0.6 {
			t.Fatalf("expected MaxDepth 0.6 got %f", res.MaxDepth)
		}
		ep1 := res.Episodes[0]
		want1 := T900x163episodeExpected{PeakIndex: 0, PeakTime: 0, PeakValue: 10, TroughIndex: 2, TroughTime: 2, TroughValue: 4, Depth: 0.6, UnderwaterDuration: 5}
		idx1 := 5
		tt1 := times[idx1]
		vv1 := vals[idx1]
		want1.RecoveryIndex = &idx1
		want1.RecoveryTime = &tt1
		want1.RecoveryValue = &vv1
		T900x163checkEpisode(t, ep1, want1)

		ep2 := res.Episodes[1]
		want2 := T900x163episodeExpected{PeakIndex: 5, PeakTime: 5, PeakValue: 10, TroughIndex: 7, TroughTime: 7, TroughValue: 8, Depth: 0.2, UnderwaterDuration: 0}
		want2.UnderwaterDuration = 3
		T900x163checkEpisode(t, ep2, want2)
	})

	t.Run("TerminalUnrecovered", func(t *testing.T) {
		times := []int64{0, 2, 4, 6}
		vals := []float64{10, 9, 8, 7}
		res, err := T900x163AnalyzeDrawdownEpisodes(times, vals)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(res.Episodes) != 1 {
			t.Fatalf("expected 1 episode, got %d", len(res.Episodes))
		}
		ep := res.Episodes[0]
		want := T900x163episodeExpected{PeakIndex: 0, PeakTime: 0, PeakValue: 10, TroughIndex: 3, TroughTime: 6, TroughValue: 7, Depth: 0.3, UnderwaterDuration: 6}
		T900x163checkEpisode(t, ep, want)
	})

	t.Run("IrregularTimestamps", func(t *testing.T) {
		times := []int64{0, 5, 7, 12}
		vals := []float64{10, 6, 5, 7}
		res, err := T900x163AnalyzeDrawdownEpisodes(times, vals)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(res.Episodes) != 1 {
			t.Fatalf("expected 1 episode, got %d", len(res.Episodes))
		}
		ep := res.Episodes[0]
		want := T900x163episodeExpected{PeakIndex: 0, PeakTime: 0, PeakValue: 10, TroughIndex: 2, TroughTime: 7, TroughValue: 5, Depth: 0.5, UnderwaterDuration: 12}
		T900x163checkEpisode(t, ep, want)
	})

	t.Run("InvalidRepeatedTimestamp", func(t *testing.T) {
		times := []int64{0, 0, 1}
		vals := []float64{1, 2, 3}
		if _, err := T900x163AnalyzeDrawdownEpisodes(times, vals); err == nil {
			t.Fatalf("expected error for repeated timestamps")
		}
	})

	t.Run("InvalidNonFiniteValue", func(t *testing.T) {
		times := []int64{0, 1, 2}
		vals := []float64{1, math.NaN(), 3}
		if _, err := T900x163AnalyzeDrawdownEpisodes(times, vals); err == nil {
			t.Fatalf("expected error for NaN value")
		}
	})

	t.Run("InvalidZeroValue", func(t *testing.T) {
		times := []int64{0, 1, 2}
		vals := []float64{1, 0, 3}
		if _, err := T900x163AnalyzeDrawdownEpisodes(times, vals); err == nil {
			t.Fatalf("expected error for zero value")
		}
	})

	t.Run("LengthMismatch", func(t *testing.T) {
		times := []int64{0, 1}
		vals := []float64{1}
		if _, err := T900x163AnalyzeDrawdownEpisodes(times, vals); err == nil {
			t.Fatalf("expected error for length mismatch")
		}
	})
}

func TestT900x163RecoveryAndSmallDepth(t *testing.T) {
	r, e := T900x163AnalyzeDrawdownEpisodes([]int64{10, 20, 30}, []float64{100, 80, 100})
	if e != nil || len(r.Episodes) != 1 || r.Episodes[0].RecoveryIndex == nil || *r.Episodes[0].RecoveryIndex != 2 || r.Episodes[0].UnderwaterDuration != 20 {
		t.Fatal(r, e)
	}
	r, e = T900x163AnalyzeDrawdownEpisodes([]int64{10, 20, 30}, []float64{1, math.Nextafter(1, 0), math.Nextafter(math.Nextafter(1, 0), 0)})
	if e != nil || len(r.Episodes) != 1 || r.Episodes[0].TroughIndex != 2 {
		t.Fatal(r, e)
	}
}

func TestT900x163TieAndCensor(t *testing.T) {
	ts := []int64{0, 3, 5, 6, 10, 100}
	vs := []float64{10, 10, 5, 5, 10, 9}
	r, e := T900x163AnalyzeDrawdownEpisodes(ts, vs)
	if e != nil || len(r.Episodes) != 2 || r.Episodes[0].PeakIndex != 1 || r.Episodes[0].TroughIndex != 2 || r.Episodes[0].UnderwaterDuration != 7 || r.Episodes[0].Censored || !r.Episodes[1].Censored || r.Episodes[1].RecoveryIndex != nil || r.Episodes[1].UnderwaterDuration != 90 {
		t.Fatal(r, e)
	}
	if ts[0] != 0 || vs[2] != 5 {
		t.Fatal("mutated inputs")
	}
	for _, times := range [][]int64{nil, {-1, math.MaxInt64}} {
		values := make([]float64, len(times))
		for i := range values {
			values[i] = 1
		}
		if _, e := T900x163AnalyzeDrawdownEpisodes(times, values); e == nil {
			t.Fatal(times)
		}
	}
}
