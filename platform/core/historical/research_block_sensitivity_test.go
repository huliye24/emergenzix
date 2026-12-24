package historical

import (
	"fmt"
	"math"
	"math/rand"
	"reflect"
	"testing"
)

func blockSensitivityNear(got, want float64) bool {
	return math.Abs(got-want) <= 1e-12*math.Max(1, math.Abs(want))
}

func TestResearchBlockSensitivityHand(t *testing.T) {
	b := []ResearchBlockMean{{"c", 9}, {"a", 1}, {"b", 2}}
	before := append([]ResearchBlockMean(nil), b...)
	got, err := LeaveOneBlockOutSensitivity(b, 3)
	if err != nil {
		t.Fatal(err)
	}
	if got.Blocks != 3 || got.RemainingPerOmission != 2 || got.OverallMean != 4 || got.OverallFloorRelation != 1 || got.MinLeaveOneOutMean != 1.5 || got.MaxLeaveOneOutMean != 5.5 || got.MaxAbsoluteChange != 2.5 || !got.AnySignChanged {
		t.Fatalf("bad summary: %+v", got)
	}
	want := []ResearchBlockExclusion{{"a", 2, 5.5, 1.5, 1, false}, {"b", 2, 5, 1, 1, false}, {"c", 2, 1.5, 2.5, -1, true}}
	if !reflect.DeepEqual(got.Exclusions, want) || !reflect.DeepEqual(b, before) {
		t.Fatalf("bad exclusions or input mutation: %+v", got.Exclusions)
	}
}
func TestResearchBlockSensitivityConstantAndNegative(t *testing.T) {
	a, e := LeaveOneBlockOutSensitivity([]ResearchBlockMean{{"b", 2}, {"a", 2}, {"c", 2}}, 2)
	if e != nil || a.OverallFloorRelation != 0 || a.MaxAbsoluteChange != 0 || a.AnySignChanged {
		t.Fatalf("constant: %+v %v", a, e)
	}
	for _, v := range a.Exclusions {
		if v.Mean != 2 || v.SignChanged || v.FloorRelation != 0 {
			t.Fatal(v)
		}
	}
	b, e := LeaveOneBlockOutSensitivity([]ResearchBlockMean{{"low", -9}, {"mid", -1}, {"high", 2}}, 0)
	if e != nil || b.OverallFloorRelation != -1 || !b.AnySignChanged || b.MaxLeaveOneOutMean != .5 {
		t.Fatalf("negative dominant block: %+v %v", b, e)
	}
}
func TestResearchBlockSensitivityTwoBlocksAndEquality(t *testing.T) {
	got, e := LeaveOneBlockOutSensitivity([]ResearchBlockMean{{"low", 1}, {"high", 3}}, 2)
	if e != nil || got.OverallMean != 2 || got.OverallFloorRelation != 0 || got.RemainingPerOmission != 1 || !got.AnySignChanged || got.MinLeaveOneOutMean != 1 || got.MaxLeaveOneOutMean != 3 || got.MaxAbsoluteChange != 1 {
		t.Fatalf("two blocks: %+v %v", got, e)
	}
	for _, x := range got.Exclusions {
		if !x.SignChanged {
			t.Fatal(x)
		}
	}
}
func TestResearchBlockSensitivityExactThresholdAndOverflowGuard(t *testing.T) {
	// Mean rounds to 1 in float64, but its exact relation to floor is above.
	near, e := LeaveOneBlockOutSensitivity([]ResearchBlockMean{{"a", 1}, {"b", math.Nextafter(1, 2)}}, 1)
	if e != nil || near.OverallMean != 1 || near.OverallFloorRelation != 1 || !near.AnySignChanged || near.Exclusions[0].SignChanged || !near.Exclusions[1].SignChanged || near.Exclusions[1].FloorRelation != 0 {
		t.Fatalf("threshold precision: %+v %v", near, e)
	}
	// A direct float64 sum overflows; exact aggregate and every output are finite.
	big, e := LeaveOneBlockOutSensitivity([]ResearchBlockMean{{"a", math.MaxFloat64}, {"b", math.MaxFloat64}}, 0)
	if e != nil || big.OverallMean != math.MaxFloat64 || big.MaxLeaveOneOutMean != math.MaxFloat64 || big.MaxAbsoluteChange != 0 {
		t.Fatalf("extreme finite: %+v %v", big, e)
	}
	cancel, e := LeaveOneBlockOutSensitivity([]ResearchBlockMean{{"a", 1e16}, {"b", 1}, {"c", -1e16}}, 0)
	if e != nil || !blockSensitivityNear(cancel.OverallMean, 1.0/3) || cancel.OverallFloorRelation != 1 {
		t.Fatalf("cancel: %+v %v", cancel, e)
	}
}
func TestResearchBlockSensitivityReference(t *testing.T) {
	r := rand.New(rand.NewSource(52))
	for n := 2; n <= 70; n++ {
		inputs := make([]ResearchBlockMean, n)
		var sum float64
		for i := range inputs {
			inputs[i] = ResearchBlockMean{fmt.Sprintf("b%04d", i), float64(r.Intn(2001)-1000) / 8}
			sum += inputs[i].MeanDifference
		}
		before := append([]ResearchBlockMean(nil), inputs...)
		got, e := LeaveOneBlockOutSensitivity(inputs, 1.25)
		if e != nil || !blockSensitivityNear(got.OverallMean, sum/float64(n)) {
			t.Fatalf("n=%d %+v %v", n, got, e)
		}
		for i, ex := range got.Exclusions {
			var brute float64
			for j, x := range inputs {
				if i != j {
					brute += x.MeanDifference
				}
			}
			if !blockSensitivityNear(ex.Mean, brute/float64(n-1)) || ex.BlockID != inputs[i].BlockID || ex.RemainingBlocks != n-1 {
				t.Fatalf("n=%d row=%d got=%+v want=%g", n, i, ex, brute/float64(n-1))
			}
		}
		if !reflect.DeepEqual(inputs, before) {
			t.Fatal("input mutated")
		}
		r.Shuffle(n, func(i, j int) { inputs[i], inputs[j] = inputs[j], inputs[i] })
		shuffled, e := LeaveOneBlockOutSensitivity(inputs, 1.25)
		if e != nil || !reflect.DeepEqual(got, shuffled) {
			t.Fatalf("not deterministic n=%d: %v", n, e)
		}
	}
}
func TestResearchBlockSensitivityInvalid(t *testing.T) {
	valid := []ResearchBlockMean{{"a", 1}, {"b", 2}}
	for _, tc := range []struct {
		name   string
		blocks []ResearchBlockMean
		floor  float64
	}{
		{"empty", nil, 0}, {"one", valid[:1], 0}, {"too many", make([]ResearchBlockMean, MaxResearchSensitivityBlocks+1), 0},
		{"duplicate", []ResearchBlockMean{{"a", 1}, {"a", 2}}, 0}, {"blank", []ResearchBlockMean{{" ", 1}, {"b", 2}}, 0},
		{"noncanonical", []ResearchBlockMean{{"a ", 1}, {"b", 2}}, 0}, {"nan", []ResearchBlockMean{{"a", math.NaN()}, {"b", 2}}, 0},
		{"infinite", []ResearchBlockMean{{"a", 1}, {"b", math.Inf(-1)}}, 0}, {"floor nan", valid, math.NaN()}, {"floor inf", valid, math.Inf(1)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, e := LeaveOneBlockOutSensitivity(tc.blocks, tc.floor)
			if e == nil || !reflect.DeepEqual(r, ResearchBlockSensitivity{}) {
				t.Fatalf("expected error and zero result, got %+v %v", r, e)
			}
		})
	}
}
func BenchmarkResearchBlockSensitivity(b *testing.B) {
	for _, n := range []int{100, 10000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			in := make([]ResearchBlockMean, n)
			for i := range in {
				in[i] = ResearchBlockMean{fmt.Sprintf("block-%06d", i), float64(i%101-50) / 8}
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if _, e := LeaveOneBlockOutSensitivity(in, 0); e != nil {
					b.Fatal(e)
				}
			}
		})
	}
}
