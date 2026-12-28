package historical

import (
	"math"
	"math/rand"
	"reflect"
	"testing"
)

func TestH65KendallTauKnown(t *testing.T) {
	tests := []struct {
		name    string
		rows    []H65RankPair
		tau     float64
		defined bool
		counts  [5]int64
	}{
		{"increasing", []H65RankPair{{1, 2, true, true}, {2, 3, true, true}, {3, 4, true, true}}, 1, true, [5]int64{3, 0, 0, 0, 0}},
		{"reverse extremes", []H65RankPair{{-math.MaxFloat64, math.MaxFloat64, true, true}, {0, 0, true, true}, {math.MaxFloat64, -math.MaxFloat64, true, true}}, -1, true, [5]int64{0, 3, 0, 0, 0}},
		{"ties", []H65RankPair{{1, 1, true, true}, {1, 2, true, true}, {2, 2, true, true}}, 0.5, true, [5]int64{1, 0, 1, 1, 0}},
		{"repeated", []H65RankPair{{1, 2, true, true}, {1, 2, true, true}, {2, 3, true, true}}, 1, true, [5]int64{2, 0, 0, 0, 1}},
		{"constant", []H65RankPair{{0, 1, true, true}, {0, 2, true, true}}, 0, false, [5]int64{0, 0, 1, 0, 0}},
		{"empty", nil, 0, false, [5]int64{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r, e := H65KendallTauB(tc.rows)
			if e != nil || r.Defined != tc.defined || math.Abs(r.Tau-tc.tau) > 1e-15 || [5]int64{r.Concordant, r.Discordant, r.XTiesOnly, r.YTiesOnly, r.BothTies} != tc.counts {
				t.Fatalf("%+v %v", r, e)
			}
		})
	}
}
func TestH65KendallMissingAndInvalid(t *testing.T) {
	rows := []H65RankPair{{1, 1, true, true}, {2, 2, true, true}, {5, 0, true, false}, {0, 8, false, true}}
	before := append([]H65RankPair(nil), rows...)
	r, e := H65KendallTauB(rows)
	if e != nil || !r.Defined || r.Tau != 1 || r.ExpectedRows != 4 || r.CompleteRows != 2 || r.MissingRows != 2 || r.PossiblePairs != 6 || r.ValidPairs != 1 || r.MissingPairs != 5 || !reflect.DeepEqual(before, rows) {
		t.Fatalf("%+v %v", r, e)
	}
	for _, bad := range [][]H65RankPair{{{math.NaN(), 1, false, true}}, {{0, math.Inf(1), true, false}}, make([]H65RankPair, H65MaxRankRows+1)} {
		if _, e := H65KendallTauB(bad); e == nil {
			t.Fatal("accepted malformed input")
		}
	}
}
func TestH65KendallReference(t *testing.T) {
	rng := rand.New(rand.NewSource(227))
	sign := func(x, y float64) int64 {
		if x < y {
			return -1
		}
		if x > y {
			return 1
		}
		return 0
	}
	for k := 0; k < 256; k++ {
		rows := make([]H65RankPair, 2+rng.Intn(30))
		for i := range rows {
			rows[i] = H65RankPair{float64(rng.Intn(6)), float64(rng.Intn(6)), rng.Intn(4) != 0, rng.Intn(4) != 0}
		}
		// Reference sums signs over ordered pairs (each twice).
		var xx, yy, xy int64
		for _, a := range rows {
			for _, b := range rows {
				if !a.HasX || !a.HasY || !b.HasX || !b.HasY {
					continue
				}
				x, y := sign(a.X, b.X), sign(a.Y, b.Y)
				xx += x * x
				yy += y * y
				xy += x * y
			}
		}
		out, err := H65KendallTauB(rows)
		if err != nil || out.Defined != (xx*yy != 0) {
			t.Fatalf("%+v %v", out, err)
		}
		if out.Defined && math.Abs(out.Tau-float64(xy)/math.Sqrt(float64(xx*yy))) > 1e-14 {
			t.Fatalf("reference disagreement %+v", out)
		}
		if out.ValidPairs != out.Concordant+out.Discordant+out.XTiesOnly+out.YTiesOnly+out.BothTies {
			t.Fatal("count mismatch")
		}
	}
}
