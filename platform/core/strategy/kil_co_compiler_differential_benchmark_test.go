package strategy

import "testing"

func kilco10Settings() KILCO10Settings {
	return KILCO10Settings{DataID: "d1", WorldID: "w1", EvaluatorID: "eval1", Cutoff: "2026-01-01T00:00:00Z"}
}

func kilco10Bench(nanos int64) KILCO10Benchmark {
	return KILCO10Benchmark{NanosPerOp: nanos, BytesPerOp: 100, AllocsPerOp: 2, Repetitions: 3, PeakMemory: 4096, Receipt: "bench-receipt"}
}

func TestKILCO10EqualBitwiseAndBenchmark(t *testing.T) {
	base := []KILCO10Output{{Value: 7, Known: true, Mask: 3}, {Value: 8, Known: false, Mask: 4}}
	opt := []KILCO10Output{{Value: 7, Known: true, Mask: 3}, {Value: 8, Known: false, Mask: 4}}
	c, err := KILCO10Compare(base, opt, 0, kilco10Settings(), kilco10Settings(), kilco10Bench(100), kilco10Bench(80), "run-receipt")
	if err != nil || c.Status != KILCO10StatusEqual || !c.Equal || !c.HasSpeedup || c.Speedup != 1.25 {
		t.Fatalf("expected equal/speedup: %+v err=%v", c, err)
	}
}

func TestKILCO10DetectsValueMaskErrorChanges(t *testing.T) {
	base := []KILCO10Output{{Value: 7, Known: true, Mask: 3, Err: ""}}
	cases := []KILCO10Output{
		{Value: 8, Known: true, Mask: 3, Err: ""},
		{Value: 7, Known: true, Mask: 1, Err: ""},
		{Value: 7, Known: true, Mask: 3, Err: "domain"},
	}
	for _, changed := range cases {
		c, _ := KILCO10Compare(base, []KILCO10Output{changed}, 0, kilco10Settings(), kilco10Settings(), kilco10Bench(100), kilco10Bench(80), "run-receipt")
		if c.Status != KILCO10StatusDifferent || c.Equal {
			t.Fatalf("changed output must differ: %+v", c)
		}
	}
}

func TestKILCO10MissingReceiptAndSettingsMismatch(t *testing.T) {
	base := []KILCO10Output{{Value: 1, Known: true, Mask: 1}}
	c, _ := KILCO10Compare(base, base, 0, kilco10Settings(), kilco10Settings(), kilco10Bench(100), kilco10Bench(80), "")
	if c.Status != KILCO10StatusUnknown {
		t.Fatalf("missing receipt must be UNKNOWN: %+v", c)
	}
	s2 := kilco10Settings()
	s2.DataID = "d2"
	c, _ = KILCO10Compare(base, base, 0, kilco10Settings(), s2, kilco10Bench(100), kilco10Bench(80), "run-receipt")
	if c.Status != KILCO10StatusUnknown || c.HasSpeedup {
		t.Fatalf("settings mismatch must not claim speedup: %+v", c)
	}
	if KILCO10CompareBenchmarkSettings(kilco10Bench(100), kilco10Bench(80)) != true {
		t.Fatal("same benchmark settings should match")
	}
}
