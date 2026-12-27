package strategy

import (
	"math"
	"math/rand"
	"testing"
)

func TestKILSR02GenerateSamplesNoNoise(t *testing.T) {
	g := NewKILSR02Generator(12345)
	samples := g.GenerateSamples("poly", 3, false, 0)
	if len(samples) != 4 {
		t.Fatalf("expected 4 samples, got %d", len(samples))
	}
	fn, l, u := KILSR02ReferenceFunction("poly")
	for i, s := range samples {
		if i == len(samples)-1 {
			// last sample beyond domain
			if s.Valid || !math.IsNaN(s.Y) {
				t.Fatalf("expected invalid sample at end, got %+v", s)
			}
			continue
		}
		if !s.Valid {
			t.Fatalf("expected valid sample at idx %d, got %+v", i, s)
		}
		exp, ok := fn(s.X)
		if !ok {
			t.Fatalf("reference function expected valid at x=%v", s.X)
		}
		if math.Abs(exp-s.Y) > 1e-6 {
			t.Fatalf("value mismatch at idx %d: expected %v got %v", i, exp, s.Y)
		}
	}
	// domain boundaries
	if samples[0].X != l || samples[len(samples)-2].X != u {
		t.Fatalf("domain boundaries mismatch: got %v..%v, expected %v..%v", samples[0].X, samples[len(samples)-2].X, l, u)
	}
}

func TestKILSR02GenerateSamplesWithNoise(t *testing.T) {
	g := NewKILSR02Generator(7)
	const noiseSeed int64 = 99
	samples := g.GenerateSamples("sine", 5, true, noiseSeed)
	if len(samples) != 6 {
		t.Fatalf("expected 6 samples, got %d", len(samples))
	}
	fn, _, _ := KILSR02ReferenceFunction("sine")
	// compute expected noise for first sample
	baseY, _ := fn(samples[0].X)
	nsrc := rand.New(rand.NewSource(noiseSeed))
	expectedY := baseY + nsrc.NormFloat64()*0.1
	if math.Abs(samples[0].Y-expectedY) > 1e-6 {
		t.Fatalf("noise mismatch: expected %v got %v", expectedY, samples[0].Y)
	}
}

func TestKILSR02ReferenceFunctionUnknown(t *testing.T) {
	fn, _, _ := KILSR02ReferenceFunction("unknown")
	y, ok := fn(5.0)
	if ok {
		t.Fatalf("expected ok=false for unknown function, got true")
	}
	if !math.IsNaN(y) {
		t.Fatalf("expected NaN for unknown function, got %v", y)
	}
}

func TestKILSR02VerifySamplesFailure(t *testing.T) {
	g := NewKILSR02Generator(1)
	samples := g.GenerateSamples("poly", 4, false, 0)
	// corrupt second sample
	samples[1].Y += 0.5
	idx := KILSR02VerifySamples(samples, "poly")
	if len(idx) != 1 || idx[0] != 1 {
		t.Fatalf("expected failure at index 1, got %v", idx)
	}
}

func TestKILSR02FilterValidInvalid(t *testing.T) {
	samp := []KILSR02Sample{{X: 1, Y: 2, Valid: true}, {X: 2, Y: 3, Valid: false}}
	v := KILSR02FilterValid(samp)
	if len(v) != 1 || !v[0].Valid {
		t.Fatalf("expected one valid sample, got %v", v)
	}
	iv := KILSR02FilterInvalid(samp)
	if len(iv) != 1 || iv[0].Valid {
		t.Fatalf("expected one invalid sample, got %v", iv)
	}
}

func TestKILSR02EqualSlices(t *testing.T) {
	a := []KILSR02Sample{{X: 1, Y: 2, Valid: true}, {X: 3, Y: 4, Valid: true}}
	b := make([]KILSR02Sample, len(a))
	copy(b, a)
	if !KILSR02EqualSlices(a, b) {
		t.Fatalf("slices should be equal")
	}
	b[1].Y = 5
	if KILSR02EqualSlices(a, b) {
		t.Fatalf("slices should differ after modification")
	}
}

func TestKILSR02GenerateSamplesZero(t *testing.T) {
	g := NewKILSR02Generator(0)
	if res := g.GenerateSamples("poly", 0, false, 0); res != nil {
		t.Fatalf("expected nil for zero n, got %v", res)
	}
}

func TestKILSR02GenerateSamplesUnknownTarget(t *testing.T) {
	g := NewKILSR02Generator(0)
	samples := g.GenerateSamples("foo", 3, false, 0)
	if len(samples) != 4 {
		t.Fatalf("expected 4 samples, got %d", len(samples))
	}
	for i, s := range samples {
		if i == len(samples)-1 {
			if s.Valid || !math.IsNaN(s.Y) {
				t.Fatalf("expected invalid sample at end, got %+v", s)
			}
			continue
		}
		if s.Valid {
			t.Fatalf("expected all samples invalid for unknown target, got %+v", s)
		}
	}
}
