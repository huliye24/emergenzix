package strategy

import (
    "testing"
    "time"
)

// buildSnapshots creates a slice of C049Snapshot with the provided spreads
// spaced by one second starting at t0.
func buildSnapshots(t0 time.Time, spreads []float64) []C049Snapshot {
    snaps := make([]C049Snapshot, len(spreads))
    for i, sp := range spreads {
        snaps[i] = C049Snapshot{Time: t0.Add(time.Duration(i) * time.Second), Bid: 100.0, Ask: 100.0 + sp}
    }
    return snaps
}

func TestDetectWidenAndRecoverSingleSpike(t *testing.T) {
    t0 := time.Now()
    // spreads: 5, 20, 8 ; threshold 10
    snaps := buildSnapshots(t0, []float64{5, 20, 8})
    analysis := DetectWidenAndRecover(snaps, 10)
    if len(analysis.WidenTimes) != 1 || len(analysis.RecoveryTimes) != 1 {
        t.Fatalf("expected one widen and one recovery, got %v widen(s) and %v recovery(s)", len(analysis.WidenTimes), len(analysis.RecoveryTimes))
    }
    expected := t0.Add(1 * time.Second) // widen at second index 1
    if !analysis.WidenTimes[0].Equal(expected) {
        t.Fatalf("expected widen at %v, got %v", expected, analysis.WidenTimes[0])
    }
    dur := analysis.RecoveryTimes[0].Sub(analysis.WidenTimes[0])
    if dur != 1*time.Second {
        t.Fatalf("expected recovery duration 1s, got %v", dur)
    }
}

func TestDetectWidenAndRecoverMultipleSpikes(t *testing.T) {
    t0 := time.Now()
    // 5, 20, 8, 12, 9, 5 ; threshold 10
    snaps := buildSnapshots(t0, []float64{5, 20, 8, 12, 9, 5})
    analysis := DetectWidenAndRecover(snaps, 10)
    if len(analysis.WidenTimes) != 2 || len(analysis.RecoveryTimes) != 2 {
        t.Fatalf("expected two widen and two recovery, got %v and %v", len(analysis.WidenTimes), len(analysis.RecoveryTimes))
    }
    if dur := analysis.RecoveryTimes[0].Sub(analysis.WidenTimes[0]); dur != 1*time.Second {
        t.Fatalf("first spike recovery duration wrong %v", dur)
    }
    if dur := analysis.RecoveryTimes[1].Sub(analysis.WidenTimes[1]); dur != 2*time.Second {
        t.Fatalf("second spike recovery duration wrong %v", dur)
    }
}

func TestRecoveryDurationsAndMax(t *testing.T) {
    t0 := time.Now()
    snaps := buildSnapshots(t0, []float64{5, 20, 8, 12, 9, 5})
    analysis := DetectWidenAndRecover(snaps, 10)
    durs := RecoveryDurations(analysis)
    if len(durs) != 2 {
        t.Fatalf("expected 2 durations, got %v", len(durs))
    }
    if durs[0] != 1*time.Second || durs[1] != 2*time.Second {
        t.Fatalf("durations not correct: %v", durs)
    }
    if max := MaxRecoveryDuration(analysis); max != 2*time.Second {
        t.Fatalf("expected max duration 2s, got %v", max)
    }
}

func TestMaxSpread(t *testing.T) {
    t0 := time.Now()
    snaps := buildSnapshots(t0, []float64{5, 20, 8})
    if MaxSpread(snaps) != 20 {
        t.Fatalf("expected max spread 20, got %v", MaxSpread(snaps))
    }
}

func TestSpreadHistogram(t *testing.T) {
    t0 := time.Now()
    snaps := buildSnapshots(t0, []float64{0.05, 0.07, 0.12, 0.19, 0.30})
    hist := SpreadHistogram(snaps, 0.1)
    expected := map[float64]int{0.0: 2, 0.1: 2, 0.2: 1}
    if len(hist) != len(expected) {
        t.Fatalf("histogram length mismatch %v vs %v", len(hist), len(expected))
    }
    for k, v := range expected {
        if hist[k] != v {
            t.Fatalf("bucket %v expected %d, got %d", k, v, hist[k])
        }
    }
}
