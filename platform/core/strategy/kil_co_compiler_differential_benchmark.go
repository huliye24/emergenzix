package strategy

import "math"

const (
	KILCO10StatusEqual     = "EQUAL"
	KILCO10StatusDifferent = "DIFFERENT"
	KILCO10StatusUnknown   = "UNKNOWN"
	KILCO10StatusInvalid   = "INVALID"
)

type KILCO10Output struct {
	Value uint64
	Known bool
	Mask  uint64
	Err   string
}

type KILCO10Settings struct {
	DataID      string
	WorldID     string
	EvaluatorID string
	Cutoff      string
}

type KILCO10Benchmark struct {
	NanosPerOp  int64
	BytesPerOp  int64
	AllocsPerOp int64
	Repetitions int
	PeakMemory  int64
	Receipt     string
}

type KILCO10Comparison struct {
	Status      string
	Equal       bool
	MaxAbsDelta float64
	HasDelta    bool
	Reasons     []string
	Speedup     float64
	HasSpeedup  bool
	Baseline    KILCO10Benchmark
	Optimized   KILCO10Benchmark
}

func KILCO10Compare(
	baseline, optimized []KILCO10Output,
	tolerance float64,
	sa, sb KILCO10Settings,
	ba, bb KILCO10Benchmark,
	receipt string,
) (KILCO10Comparison, error) {
	out := KILCO10Comparison{Status: KILCO10StatusUnknown, Baseline: ba, Optimized: bb}
	if tolerance < 0 || math.IsNaN(tolerance) || math.IsInf(tolerance, 0) {
		return out, nil
	}
	if len(baseline) != len(optimized) {
		out.Reasons = append(out.Reasons, "output_length_mismatch")
		return out, nil
	}
	if sa != sb {
		out.Reasons = append(out.Reasons, "settings_mismatch")
		return out, nil
	}
	if receipt == "" || ba.Receipt == "" || bb.Receipt == "" {
		out.Reasons = append(out.Reasons, "missing_receipt")
		return out, nil
	}
	if ba.Repetitions < 2 || bb.Repetitions < 2 || ba.NanosPerOp <= 0 || bb.NanosPerOp <= 0 {
		out.Reasons = append(out.Reasons, "insufficient_benchmark_evidence")
		return out, nil
	}
	maxDelta := 0.0
	for i := range baseline {
		a, b := baseline[i], optimized[i]
		if a.Known != b.Known || a.Mask != b.Mask || a.Err != b.Err {
			out.Reasons = append(out.Reasons, "mask_or_error_mismatch")
			out.Status = KILCO10StatusDifferent
			return out, nil
		}
		delta := math.Abs(float64(a.Value) - float64(b.Value))
		if delta > maxDelta {
			maxDelta = delta
		}
		if tolerance == 0 && a.Value != b.Value {
			out.Reasons = append(out.Reasons, "bitwise_value_mismatch")
			out.Status = KILCO10StatusDifferent
			out.MaxAbsDelta, out.HasDelta = maxDelta, true
			return out, nil
		}
		if tolerance > 0 && delta > tolerance {
			out.Reasons = append(out.Reasons, "tolerance_exceeded")
			out.Status = KILCO10StatusDifferent
			out.MaxAbsDelta, out.HasDelta = maxDelta, true
			return out, nil
		}
	}
	out.Status = KILCO10StatusEqual
	out.Equal = true
	out.MaxAbsDelta, out.HasDelta = maxDelta, true
	out.Speedup = float64(ba.NanosPerOp) / float64(bb.NanosPerOp)
	out.HasSpeedup = true
	return out, nil
}

func KILCO10CompareBenchmarkSettings(a, b KILCO10Benchmark) bool {
	return a.Repetitions == b.Repetitions && a.BytesPerOp == b.BytesPerOp &&
		a.AllocsPerOp == b.AllocsPerOp && a.PeakMemory == b.PeakMemory
}
