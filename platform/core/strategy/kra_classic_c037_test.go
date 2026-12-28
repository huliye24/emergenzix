package strategy

import (
	"math"
	"reflect"
	"testing"
)

func c037Fixture(a, b []float64) (C037Config, []C037Observation, []C037Observation) {
	const start int64 = 1000
	const step int64 = 100
	mk := func(values []float64) []C037Observation {
		o := make([]C037Observation, len(values))
		for i, v := range values {
			s := start + int64(i)*step
			o[i] = C037Observation{Start: s, End: s + step, AvailableAt: s + step, ReturnBP: v, Known: true}
		}
		return o
	}
	return C037Config{DatasetVersion: "synthetic-v1", MarketX: "X", MarketY: "Y", Partition: "SYNTHETIC", Cutoff: start + int64(len(a))*step + 10, Lags: []int{2, -2, 0, 1, -1}, MinCommonSamples: 4}, mk(a), mk(b)
}

// Independent two-pass centered Pearson reference; does not share the
// implementation's pair, accumulator or mask routines.
func c037Reference(a, b []C037Observation, lag, anchors int) float64 {
	p, q := make([]float64, anchors), make([]float64, anchors)
	var sp, sq float64
	for i := 0; i < anchors; i++ {
		if lag < 0 {
			p[i] = a[i].ReturnBP
			q[i] = b[i+(-lag)].ReturnBP
		} else if lag > 0 {
			p[i] = b[i].ReturnBP
			q[i] = a[i+lag].ReturnBP
		} else {
			p[i] = a[i].ReturnBP
			q[i] = b[i].ReturnBP
		}
		sp += p[i]
		sq += q[i]
	}
	sp /= float64(anchors)
	sq /= float64(anchors)
	var ss, tt, st float64
	for i := range p {
		d, e := p[i]-sp, q[i]-sq
		ss += d * d
		tt += e * e
		st += d * e
	}
	return st / math.Sqrt(ss*tt)
}

func TestC037LeadLagDirectionsAndReference(t *testing.T) {
	// Nonlinear values identify the true shifted relationship unlike an
	// increasing line, which correlates equally at all lags.
	x := []float64{6, -3, 2, 9, -8, 5, 1, -4, 7, -2, 3}
	y := append([]float64{11}, x[:len(x)-1]...)
	for _, swap := range []bool{false, true} {
		a, b := x, y
		want := -1
		if swap {
			a, b = y, x
			want = 1
		}
		cfg, xa, yb := c037Fixture(a, b)
		oldX := append([]C037Observation(nil), xa...)
		oldY := append([]C037Observation(nil), yb...)
		oldLags := append([]int(nil), cfg.Lags...)
		got, err := C037LeadLagDiagnostic(cfg, xa, yb)
		if err != nil || !got.BestKnown || got.BestLag != want || math.Abs(got.BestCorrelation-1) > 1e-12 || got.CommonAnchors != len(a)-2 || got.ExpectedAnchors != len(a)-2 {
			t.Fatalf("swap=%v got=%+v err=%v", swap, got, err)
		}
		for i, r := range got.Lags {
			wantLag := i - 2
			ref := c037Reference(xa, yb, wantLag, len(a)-2)
			if r.Lag != wantLag || !r.CorrelationKnown || math.Abs(r.Correlation-ref) > 1e-12 {
				t.Fatalf("lag %d mismatch %+v vs %g", wantLag, r, ref)
			}
		}
		if !reflect.DeepEqual(oldX, xa) || !reflect.DeepEqual(oldY, yb) || !reflect.DeepEqual(oldLags, cfg.Lags) {
			t.Fatal("caller input mutated")
		}
		cfg.Lags = []int{-2, -1, 0, 1, 2}
		again, err := C037LeadLagDiagnostic(cfg, xa, yb)
		if err != nil || !reflect.DeepEqual(got, again) {
			t.Fatal("candidate ordering nondeterministic")
		}
	}
	cfg, a, b := c037Fixture(x, x)
	got, err := C037LeadLagDiagnostic(cfg, a, b)
	if err != nil || !got.BestKnown || got.BestLag != 0 || got.Lags[2].SignFollowing.Known {
		t.Fatalf("zero-lag must be descriptive only: %+v, error %v", got, err)
	}
}

func TestC037OriginalLinearCounterexamplesRemainUnknown(t *testing.T) {
	for _, p := range [][2][]float64{
		{{1, 2, 3, 4, 5, 6}, {0, 1, 2, 3, 4, 5}},
		{{1, 2, 3, 4, 5, 6}, {1, 2, 3, 4, 5, 6}},
	} {
		cfg, x, y := c037Fixture(p[0], p[1])
		got, err := C037LeadLagDiagnostic(cfg, x, y)
		if err != nil || got.BestKnown || got.Reason != "UNKNOWN_TIED_ABSOLUTE_CORRELATION" || len(got.Lags) != 5 {
			t.Fatalf("linear fixture must not invent a winning lag: %+v err=%v", got, err)
		}
		for _, d := range got.Lags {
			if !d.CorrelationKnown || math.Abs(d.Correlation-1) > 1e-12 {
				t.Fatalf("expected equal correlation: %+v", d)
			}
		}
	}
	// Exact second original fixture has only three comparable anchors.
	original, ox, oy := c037Fixture([]float64{1, 2, 3, 4, 5}, []float64{1, 2, 3, 4, 5})
	unknown, err := C037LeadLagDiagnostic(original, ox, oy)
	if err != nil || unknown.BestKnown || unknown.Reason != "UNKNOWN_INSUFFICIENT_COMMON_SAMPLES" || unknown.CommonAnchors != 3 {
		t.Fatalf("short original fixture falsely nominated a lag: %+v %v", unknown, err)
	}
	cfg, x, y := c037Fixture([]float64{1, 1, 1, 1, 1, 1}, []float64{2, 3, 1, 4, 6, -2})
	got, err := C037LeadLagDiagnostic(cfg, x, y)
	if err != nil || got.BestKnown || got.Reason != "UNKNOWN_UNDEFINED_CORRELATION" {
		t.Fatalf("constant series %+v %v", got, err)
	}
}

func TestC037AvailabilityAndCommonMask(t *testing.T) {
	cfg, x, y := c037Fixture([]float64{2, -1, 4, 3, -2, 8, 1, -7}, []float64{7, 3, -1, -4, 2, 5, -8, 1})
	cfg.Lags = []int{-1, 1}
	x[1].Known = false
	x[1].ReturnBP = 0
	x[1].AvailableAt = 0
	// Available after target START, even though before close.
	y[4].AvailableAt++
	got, err := C037LeadLagDiagnostic(cfg, x, y)
	if err != nil || got.ExpectedAnchors != 7 || got.CommonAnchors != 4 || got.ExcludedMissing != 2 || got.ExcludedLate != 1 {
		t.Fatalf("expected common anchor mask 2,3,5,6: %+v err=%v", got, err)
	}
	for _, d := range got.Lags {
		if d.SignFollowing.Valid != 4 || d.SignFollowing.Expected != 7 || d.SignFollowing.Unknown != 3 || !d.SignFollowing.Known || d.AlwaysLong.Valid != 4 || d.AlwaysFlat.Valid != 4 {
			t.Fatalf("incomparable denominator %+v", d)
		}
	}
	cfg.MinCommonSamples = 5
	got, err = C037LeadLagDiagnostic(cfg, x, y)
	if err != nil || got.BestKnown || got.Reason != "UNKNOWN_INSUFFICIENT_COMMON_SAMPLES" || got.Lags[0].SignFollowing.Known {
		t.Fatalf("insufficient overlap must not report result: %+v %v", got, err)
	}
}

func TestC037NoTradableLeadWhenDelayedAndRejectsShiftedGrid(t *testing.T) {
	v := []float64{6, -3, 2, 9, -8, 5, 1, -4, 7}
	shifted := append([]float64{11}, v[:len(v)-1]...)
	cfg, x, y := c037Fixture(v, shifted)
	cfg.Lags = []int{-1, 0, 1}
	cfg.Cutoff += 200
	// The X return becomes available two full steps after its event.
	// A close-time or index-only method falsely reports a leading signal.
	for i := range x {
		x[i].AvailableAt += 200
	}
	got, err := C037LeadLagDiagnostic(cfg, x, y)
	if err != nil || got.BestKnown || got.CommonAnchors != 0 || got.ExcludedLate != len(v)-1 || got.Reason != "UNKNOWN_INSUFFICIENT_COMMON_SAMPLES" {
		t.Fatalf("post-target availability falsely declared lead: %+v %v", got, err)
	}
	cfg, x, y = c037Fixture(v, v)
	cfg.Cutoff += 100
	for i := range y {
		y[i].Start += 100
		y[i].End += 100
		y[i].AvailableAt += 100
	}
	if _, err := C037LeadLagDiagnostic(cfg, x, y); err == nil {
		t.Fatal("different event grids silently aligned")
	}
}

func TestC037EconomicsPreservesNegativeAndFlatRows(t *testing.T) {
	cfg, x, y := c037Fixture([]float64{5, -5, 0, 2, -3, 7}, []float64{9, 3, 4, 1, -2, -4})
	cfg.Lags = []int{-1}
	cfg.FeeBP = .5
	cfg.SlippageBP = 1
	cfg.FundingBP = .5
	got, err := C037LeadLagDiagnostic(cfg, x, y)
	if err != nil {
		t.Fatal(err)
	}
	d := got.Lags[0]
	// Chronological net results: +1,-6,0,-4,+2; flat pays no cost.
	want := C037Economics{Valid: 5, Expected: 5, Positions: 4, Longs: 2, Shorts: 2, Flat: 1, Losses: 2, MeanNetBP: -7.0 / 5, TotalNetBP: -7, MaxDrawdownBP: 10, LeftTailBP: -6, TotalCostBP: 8, Known: true}
	if !reflect.DeepEqual(d.SignFollowing, want) {
		t.Fatalf("economic diagnostic got %+v want %+v", d.SignFollowing, want)
	}
	if d.AlwaysLong.Valid != 5 || d.AlwaysLong.TotalNetBP != -8 || d.AlwaysLong.TotalCostBP != 10 || d.AlwaysLong.MaxDrawdownBP != 11 || d.AlwaysLong.LeftTailBP != -6 || d.AlwaysLong.Losses != 3 || d.AlwaysFlat.Valid != 5 || d.AlwaysFlat.Flat != 5 || d.AlwaysFlat.TotalCostBP != 0 || d.AlwaysFlat.TotalNetBP != 0 {
		t.Fatalf("fixed baselines incorrect %+v %+v", d.AlwaysLong, d.AlwaysFlat)
	}
	cfg.Lags = []int{1}
	swap, err := C037LeadLagDiagnostic(cfg, y, x)
	if err != nil || !reflect.DeepEqual(swap.Lags[0].SignFollowing, want) {
		t.Fatalf("positive lag economics %+v %v", swap, err)
	}
}

func TestC037RejectsInvalidFiniteGridMetadataAndScope(t *testing.T) {
	for _, tc := range []struct {
		name  string
		alter func(*C037Config, []C037Observation, []C037Observation)
	}{
		{"duplicate lag", func(c *C037Config, x, y []C037Observation) { c.Lags = []int{1, 1} }},
		{"out of range lag", func(c *C037Config, x, y []C037Observation) { c.Lags = []int{-33} }},
		{"empty lag", func(c *C037Config, x, y []C037Observation) { c.Lags = nil }},
		{"minimum overlap", func(c *C037Config, x, y []C037Observation) { c.MinCommonSamples = 2 }},
		{"sealed partition", func(c *C037Config, x, y []C037Observation) { c.Partition = "SEALED_TEST" }},
		{"blank version", func(c *C037Config, x, y []C037Observation) { c.DatasetVersion = "" }},
		{"same market", func(c *C037Config, x, y []C037Observation) { c.MarketY = c.MarketX }},
		{"unaligned grid", func(c *C037Config, x, y []C037Observation) { y[2].Start++ }},
		{"gapped grid", func(c *C037Config, x, y []C037Observation) { x[2].Start++; x[2].End++; y[2].Start++; y[2].End++ }},
		{"future known availability", func(c *C037Config, x, y []C037Observation) { x[2].AvailableAt = c.Cutoff + 1 }},
		{"availability before period end", func(c *C037Config, x, y []C037Observation) { x[2].AvailableAt = x[2].End - 1 }},
		{"future interval", func(c *C037Config, x, y []C037Observation) { c.Cutoff = x[0].End }},
		{"nan", func(c *C037Config, x, y []C037Observation) { x[2].ReturnBP = math.NaN() }},
		{"inf", func(c *C037Config, x, y []C037Observation) { x[2].ReturnBP = math.Inf(1) }},
		{"less than total loss", func(c *C037Config, x, y []C037Observation) { x[2].ReturnBP = -10001 }},
		{"positive overflow budget", func(c *C037Config, x, y []C037Observation) { x[2].ReturnBP = 1000001 }},
		{"missing hidden value", func(c *C037Config, x, y []C037Observation) { x[2].Known = false }},
		{"negative fee", func(c *C037Config, x, y []C037Observation) { c.FeeBP = -1 }},
		{"nonfinite slippage", func(c *C037Config, x, y []C037Observation) { c.SlippageBP = math.Inf(1) }},
		{"combined cost", func(c *C037Config, x, y []C037Observation) { c.FeeBP = 999999; c.FundingBP = 2 }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg, x, y := c037Fixture([]float64{1, -2, 4, 3, 2, 6}, []float64{0, 2, 1, 3, -2, 8})
			tc.alter(&cfg, x, y)
			got, err := C037LeadLagDiagnostic(cfg, x, y)
			if err == nil || !reflect.DeepEqual(got, C037Report{}) {
				t.Fatalf("invalid input accepted %+v %v", got, err)
			}
		})
	}
	cfg, x, y := c037Fixture([]float64{1, 2, 3, 4, 5, 6}, []float64{1, 2, 3, 4, 5, 6})
	if _, err := C037LeadLagDiagnostic(cfg, x[:4], y); err == nil {
		t.Fatal("unequal length accepted")
	}
	if _, err := C037LeadLagDiagnostic(cfg, make([]C037Observation, 100001), make([]C037Observation, 100001)); err == nil {
		t.Fatal("row budget ignored")
	}
	cfg.Lags = nil
	for k := -32; k <= 32; k++ {
		cfg.Lags = append(cfg.Lags, k)
	}
	if _, err := C037LeadLagDiagnostic(cfg, make([]C037Observation, 100000), make([]C037Observation, 100000)); err == nil {
		t.Fatal("work budget ignored")
	}
}

func TestC037NegativeCorrelationAndExtremeBoundedValues(t *testing.T) {
	a := []float64{1000000, -10000, 999999, -9999, 123456, -100, 1, 20, 40}
	b := make([]float64, len(a))
	b[0] = 2
	for i := 1; i < len(a); i++ {
		b[i] = -a[i-1] / 100
	}
	cfg, x, y := c037Fixture(a, b)
	cfg.Lags = []int{-1}
	got, err := C037LeadLagDiagnostic(cfg, x, y)
	if err != nil || !got.BestKnown || got.BestLag != -1 || math.Abs(got.BestCorrelation+1) > 1e-12 || got.Lags[0].SignFollowing.TotalNetBP >= 0 {
		t.Fatalf("negative link must preserve adverse economics %+v %v", got, err)
	}
}

// A missing future target for the longer lag must not delete an otherwise
// eligible loss from the shorter lag's independently observed diagnostic.
// The common-complete-case result is conditional, not a realized return.
func TestC037CrossLagMissingDoesNotHideIndependentLoss(t *testing.T) {
	cfg, x, y := c037Fixture([]float64{1, 2, -1, 3, -2, 4, -3, 5}, []float64{0, -100, 0, 1, 1, -1, 1, -1})
	cfg.Lags = []int{-1, -2}
	y[2].Known = false
	y[2].AvailableAt = 0
	got, err := C037LeadLagDiagnostic(cfg, x, y)
	if err != nil || got.ExpectedAnchors != 6 || got.CommonAnchors != 4 || got.ExcludedMissing != 2 {
		t.Fatalf("unexpected common-complete-case counters %+v %v", got, err)
	}
	short := got.Lags[1]
	if short.Lag != -1 || short.SignFollowing.TotalNetBP != 2 {
		t.Fatalf("negative control must show conditional +2 bp: %+v", short)
	}
	// This field is intentionally accessed reflectively so the exact same
	// regression compiles against the previous version and fails with the
	// observed omission instead of only a missing-field compile error.
	independent := reflect.ValueOf(short).FieldByName("IndependentSignFollowing")
	if !independent.IsValid() {
		t.Fatalf("conditional +2 bp hides eligible -100 bp row: missing independent observed diagnostic")
	}
	econ, ok := independent.Interface().(C037Economics)
	if !ok || !econ.Known || econ.TotalNetBP != -98 || econ.Valid != 5 || econ.Expected != 6 || econ.Unknown != 1 || econ.LeftTailBP != -100 || econ.Losses != 2 {
		t.Fatalf("independent shorter-lag losses not preserved on shared horizon: %+v", econ)
	}
	for name, want := range map[string]int64{"IndependentEligible": 5, "IndependentMissing": 1, "IndependentLate": 0, "CrossLagExcludedEligible": 1, "TailOutsideSharedHorizon": 1} {
		f := reflect.ValueOf(short).FieldByName(name)
		if !f.IsValid() || f.Int() != want {
			t.Fatalf("%s want %d in %+v", name, want, short)
		}
	}
	scope := reflect.ValueOf(got).FieldByName("EconomicsScope")
	if !scope.IsValid() || scope.String() != "CONDITIONAL_COMPLETE_CASES_AND_SEPARATE_ELIGIBLE_PAIRS_NOT_REALIZED_RETURNS" {
		t.Fatalf("missing explicit conditional/non-realized scope: %+v", got)
	}
}

// Exact offset reference: x=[2,0,0,0], y=[1,2,1,0]. In integer ULP
// coordinates n*sum(x*y)-sum(x)*sum(y) = 4*2-2*4 = 0.
func TestC037NearConstantZeroCovariance(t *testing.T) {
	ulp := math.Ldexp(1, -39)
	x0 := []float64{10000 + 2*ulp, 10000, 10000, 10000}
	y0 := []float64{10000 + ulp, 10000 + 2*ulp, 10000 + ulp, 10000}
	for _, swap := range []bool{false, true} {
		x, y := x0, y0
		if swap {
			x, y = y, x
		}
		cfg, a, b := c037Fixture(x, y)
		cfg.Lags = []int{0}
		r, e := C037LeadLagDiagnostic(cfg, a, b)
		if e != nil || len(r.Lags) != 1 || !r.Lags[0].CorrelationKnown || r.Lags[0].Correlation != 0 || r.BestKnown || r.Reason != "UNKNOWN_NO_ASSOCIATION" {
			t.Fatalf("spurious association swap=%v: %+v %v", swap, r, e)
		}
	}
}
func TestC037SubnormalExactPerfectCorrelation(t *testing.T) {
	s := math.SmallestNonzeroFloat64
	x := []float64{s, 2 * s, 3 * s, 4 * s}
	y := []float64{4 * s, 3 * s, 2 * s, s}
	cfg, a, b := c037Fixture(x, y)
	cfg.Lags = []int{0}
	r, e := C037LeadLagDiagnostic(cfg, a, b)
	if e != nil || !r.BestKnown || r.BestCorrelation != -1 {
		t.Fatalf("exact subnormal perfect link falsely undefined: %+v %v", r, e)
	}
}
