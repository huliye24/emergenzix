package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"math"
	"reflect"
	"testing"
)

func KILQB06Hash(s string) string { h := sha256.Sum256([]byte(s)); return hex.EncodeToString(h[:]) }
func KILQB06Fixture(v []float64) (KILQB06Plan, []KILQB06Reward) {
	p := KILQB06Plan{Scope: "SYNTHETIC_DEVELOPMENT", Snapshot: KILQB06Hash("snapshot"), RewardUnit: "REWARD_SCORE", FrozenAt: 10, Cutoff: 100, BetaPPM: 500000, K: 2, Trim: 1, QuantileNum: 1, QuantileDen: 4, Offset: 2}
	for i := range v {
		p.ExpectedIDs = append(p.ExpectedIDs, KILQB06Hash(string(rune('A'+i))))
	}
	sha := KILQB06PlanSHA(p)
	var rows []KILQB06Reward
	for i, x := range v {
		rows = append(rows, KILQB06Reward{p.ExpectedIDs[i], sha, "KNOWN", 20 + int64(i), 30 + int64(i), x})
	}
	return p, rows
}
func TestKILQB06HandValuesAndOutlier(t *testing.T) {
	p, v := KILQB06Fixture([]float64{1, 2, 3, 100})
	before := append([]KILQB06Reward(nil), v...)
	r, e := KILQB06Compare(p, v, nil)
	if e != nil || r.Mean.Value != 26.5 || r.Median.Value != 2.5 || r.Trimmed.Value != 2.5 || r.LowerQuantile.Value != 1 || r.LowerRank != 1 || r.MedianQ.Value != 4.5 || r.ActualVerified || !reflect.DeepEqual(v, before) {
		t.Fatal(r, e)
	}
	mt := KILQB06MT07{r.PlanSHA, r.SequenceSHA, 4, 2, 500000, true, 77.75}
	q, e := KILQB06Compare(p, v, &mt)
	if e != nil || !q.CallerMT07Q.Known || q.CallerMT07Q.Value != 77.75 {
		t.Fatal(q, e)
	}
	v[0], v[3] = v[3], v[0]
	again, e := KILQB06Compare(p, v, &mt)
	if e != nil || !reflect.DeepEqual(q, again) {
		t.Fatal(again, e)
	}
}
func TestKILQB06NegativeTiesUnknown(t *testing.T) {
	p, v := KILQB06Fixture([]float64{-9, -5, -5, -1})
	r, e := KILQB06Compare(p, v, nil)
	if e != nil || r.Median.Value != -5 || r.Trimmed.Value != -5 || r.Mean.Value != -5 || r.LowerQuantile.Value != -9 {
		t.Fatal(r, e)
	}
	v[1].Status = "FAILED"
	v[1].Value = 0
	v[2].Status = "UNKNOWN"
	v[2].AvailableAt = v[2].EventAt + 1
	v[2].Value = 0
	v[3].AvailableAt = 101
	r, e = KILQB06Compare(p, v, nil)
	if e != nil || r.Eligible != 1 || r.Failed != 1 || r.ExplicitUnknown != 1 || r.Missing != 1 || r.Expected != 4 || r.Trimmed.Known || r.Mean.Value != -9 {
		t.Fatal(r, e)
	}
	q, e := KILQB06Compare(p, v[:3], nil)
	if e != nil || !reflect.DeepEqual(q, r) {
		t.Fatal(q, e)
	}
	mt := KILQB06MT07{r.PlanSHA, r.SequenceSHA, 1, 2, 500000, true, -7}
	if _, e := KILQB06Compare(p, v, &mt); e == nil {
		t.Fatal("insufficient top-k support")
	}
}
func TestKILQB06WideFiniteAndMalformed(t *testing.T) {
	p, v := KILQB06Fixture([]float64{1e300, 1e300, -1e300, -1e300})
	r, e := KILQB06Compare(p, v, nil)
	if e != nil || r.Mean.Value != 0 || r.Median.Value != 0 || r.Trimmed.Value != 0 {
		t.Fatal(r, e)
	}
	for _, x := range []float64{math.NaN(), math.Inf(1), math.MaxFloat64} {
		v[0].Value = x
		if q, e := KILQB06Compare(p, v, nil); e == nil || q.Expected != 0 {
			t.Fatal(q, e)
		}
	}
	p, v = KILQB06Fixture([]float64{1, 2})
	if _, e := KILQB06Compare(p, append(v, v[0]), nil); e == nil {
		t.Fatal("duplicate")
	}
	r, e = KILQB06Compare(p, nil, nil)
	if e != nil || r.Mean.Known || r.Missing != 2 {
		t.Fatal(r, e)
	}
}

func TestKILQB06ExactTopKAndUnderflow(t *testing.T) {
	p, v := KILQB06Fixture([]float64{1, 2, 3, 100})
	r, e := KILQB06Compare(p, v, nil)
	if e != nil {
		t.Fatal(e)
	}
	for _, bad := range []float64{3, 102} {
		mt := KILQB06MT07{r.PlanSHA, r.SequenceSHA, 4, 2, 500000, true, bad}
		if q, e := KILQB06Compare(p, v, &mt); e == nil || q.CallerMT07Q.Known {
			t.Errorf("in-range wrong top-k result admitted: %v", bad)
		}
	}
	p, v = KILQB06Fixture([]float64{math.SmallestNonzeroFloat64, 0})
	r, e = KILQB06Compare(p, v, nil)
	if e != nil || r.Mean.Known || r.Median.Known {
		t.Errorf("nonzero half-ULP represented as known zero")
	}
	exact := reflect.ValueOf(r.Mean).FieldByName("Exact")
	if !exact.IsValid() || exact.String() == "" || exact.String() == "0" {
		t.Errorf("exact nonzero underflow missing")
	}
}

func TestKILQB06UnknownReceiptAvailability(t *testing.T) {
	p, v := KILQB06Fixture([]float64{1, 2, 3, 4})
	sentinel := v[2]
	sentinel.Status = "UNKNOWN"
	sentinel.AvailableAt = 0
	sentinel.Value = 0
	omitted := append(append([]KILQB06Reward(nil), v[:2]...), v[3:]...)
	want, e := KILQB06Compare(p, omitted, nil)
	if e != nil {
		t.Fatal(e)
	}
	got, e := KILQB06Compare(p, append(append([]KILQB06Reward(nil), omitted...), sentinel), nil)
	if e != nil || !reflect.DeepEqual(want, got) || got.Received != 3 || got.Missing != 1 || got.ExplicitUnknown != 0 {
		t.Errorf("unreceived placeholder alters as-of evidence")
	}
	seen := sentinel
	seen.AvailableAt = seen.EventAt + 1
	got, e = KILQB06Compare(p, append(append([]KILQB06Reward(nil), omitted...), seen), nil)
	if e != nil || got.Received != 4 || got.Missing != 0 || got.ExplicitUnknown != 1 || got.SequenceSHA == want.SequenceSHA {
		t.Errorf("visible UNKNOWN receipt not retained")
	}
	late := seen
	late.AvailableAt = p.Cutoff + 1
	late.Value = math.NaN()
	late.ID = "unseen"
	got, e = KILQB06Compare(p, append(append([]KILQB06Reward(nil), omitted...), late), nil)
	if e != nil || !reflect.DeepEqual(want, got) {
		t.Errorf("unseen late malformed payload alters as-of evidence")
	}
	seen.AvailableAt = seen.EventAt - 1
	if q, e := KILQB06Compare(p, append(append([]KILQB06Reward(nil), omitted...), seen), nil); e == nil || q.Expected != 0 {
		t.Errorf("early UNKNOWN receipt accepted")
	}
}
