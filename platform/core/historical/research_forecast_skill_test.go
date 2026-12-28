package historical

import (
	"math"
	"math/rand"
	"reflect"
	"testing"
)

func h66Input(rows []H66LossRow) H66SkillInput {
	return H66SkillInput{"fixed-w", "squared-error", 0, rows}
}

func TestH66ForecastSkillKnown(t *testing.T) {
	cases := []struct {
		name     string
		rows     []H66LossRow
		nz, want float64
		status   string
		defined  bool
	}{
		{"better", []H66LossRow{{1, 4, true, true}, {2, 2, true, true}}, 0, .5, "DEFINED", true},
		{"worse", []H66LossRow{{3, 1, true, true}, {5, 3, true, true}}, 0, -1, "DEFINED", true},
		{"perfect", []H66LossRow{{0, 1, true, true}}, 0, 1, "DEFINED", true},
		{"equal", []H66LossRow{{1, 1, true, true}}, 0, 0, "DEFINED", true},
		{"zero", []H66LossRow{{1, 0, true, true}}, 0, 0, "ZERO_BENCHMARK", false},
		{"both zero", []H66LossRow{{0, 0, true, true}}, 0, 0, "ZERO_BENCHMARK", false},
		{"near zero", []H66LossRow{{1, 1e-12, true, true}}, 1e-12, 0, "NEAR_ZERO_BENCHMARK", false},
		{"small positive", []H66LossRow{{5e-301, 1e-300, true, true}}, 0, .5, "DEFINED", true},
		{"max sums", []H66LossRow{{math.MaxFloat64, math.MaxFloat64, true, true}, {math.MaxFloat64, math.MaxFloat64, true, true}}, 0, 0, "DEFINED", true},
		{"empty", nil, 0, 0, "NO_COMPLETE_PAIRS", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := h66Input(tc.rows)
			in.NearZero = tc.nz
			r, e := H66ForecastSkill(in)
			if e != nil || r.SkillDefined != tc.defined || r.Status != tc.status || r.Skill != tc.want {
				t.Fatalf("%+v %v", r, e)
			}
		})
	}
}
func TestH66ForecastSkillMissing(t *testing.T) {
	rows := []H66LossRow{{2, 4, true, true}, {0, 10, false, true}, {100, 0, true, false}, {0, 0, false, false}}
	before := append([]H66LossRow(nil), rows...)
	r, e := H66ForecastSkill(h66Input(rows))
	if e != nil || r.Skill != .5 || r.Expected != 4 || r.Complete != 1 || r.Missing != 3 || r.CandidateMissing != 2 || r.BenchmarkMissing != 2 || r.MeanCandidate != 2 || r.MeanBenchmark != 4 || !reflect.DeepEqual(before, rows) {
		t.Fatalf("%+v %v", r, e)
	}
}
func TestH66ForecastSkillReference(t *testing.T) {
	rng := rand.New(rand.NewSource(228))
	for k := 0; k < 128; k++ {
		rows := make([]H66LossRow, 1+rng.Intn(32))
		var c, b, n int
		for i := range rows {
			x, y := rng.Intn(40), rng.Intn(40)
			cx, by := rng.Intn(3) != 0, rng.Intn(3) != 0
			rows[i] = H66LossRow{float64(x), float64(y), cx, by}
			if cx && by {
				c += x
				b += y
				n++
			}
		}
		r, e := H66ForecastSkill(h66Input(rows))
		if e != nil || r.Complete != n || r.SkillDefined != (n > 0 && b > 0) {
			t.Fatalf("%+v %v", r, e)
		}
		if n > 0 && (r.MeanCandidate != float64(c)/float64(n) || r.MeanBenchmark != float64(b)/float64(n)) {
			t.Fatalf("mean mismatch %+v", r)
		}
		if r.SkillDefined && math.Abs(r.Skill-float64(b-c)/float64(b)) > 1e-14 {
			t.Fatalf("skill mismatch %+v", r)
		}
	}
}
func TestH66ForecastSkillRejectInvalid(t *testing.T) {
	for _, rows := range [][]H66LossRow{
		{{math.NaN(), 1, false, true}}, {{0, math.Inf(1), true, false}}, {{-1, 1, true, true}}, make([]H66LossRow, H66MaxLossRows+1),
		{{math.MaxFloat64, math.SmallestNonzeroFloat64, true, true}},
		{{0, math.SmallestNonzeroFloat64, true, true}, {0, 0, true, true}},
	} {
		if _, e := H66ForecastSkill(h66Input(rows)); e == nil {
			t.Fatal("accepted invalid or unrepresentable loss")
		}
	}
	for _, in := range []H66SkillInput{{"", "loss", 0, nil}, {"w", "", 0, nil}, {"w", "loss", -1, nil}, {"w", "loss", math.NaN(), nil}} {
		if _, e := H66ForecastSkill(in); e == nil {
			t.Fatal("accepted metadata")
		}
	}
}
