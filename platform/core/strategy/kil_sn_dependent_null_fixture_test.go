package strategy

import (
	"math"
	"reflect"
	"testing"
)

func TestKILSN03DeterministicOutputs(t *testing.T) {
	f1, err := KILSN03NewKILSN03Fixture(50, 3, 42, 1001, 0.5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	feat1, tgt1 := f1.Generate()

	f2, err := KILSN03NewKILSN03Fixture(50, 3, 42, 1001, 0.5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	feat2, tgt2 := f2.Generate()

	if !reflect.DeepEqual(feat1, feat2) {
		t.Errorf("feature sequences differ for same seed")
	}
	if !reflect.DeepEqual(tgt1, tgt2) {
		t.Errorf("target sequences differ for same seed")
	}
}

func TestKILSN03InvalidCoefficient(t *testing.T) {
	if _, err := KILSN03NewKILSN03Fixture(10, 2, 1, 2, 1.2); err == nil {
		t.Errorf("expected error for coefficient >= 1")
	}
	if _, err := KILSN03NewKILSN03Fixture(10, 2, 1, 2, -1.5); err == nil {
		t.Errorf("expected error for coefficient <= -1")
	}
}

func TestKILSN03DifferentSeedsDistinctSeries(t *testing.T) {
	f, err := KILSN03NewKILSN03Fixture(50, 3, 42, 99, 0.5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	feats, tgt := f.Generate()
	if reflect.DeepEqual(feats[0], tgt) {
		t.Errorf("feature column equals target series; streams should be distinct")
	}
}

func TestKILSN03OverflowBounds(t *testing.T) {
	f, err := KILSN03NewKILSN03Fixture(10000, 2, 1, 2, 0.9999)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	feats, tgt := f.Generate()
	for _, col := range feats {
		for _, v := range col {
			if math.IsInf(v, 0) || math.IsNaN(v) {
				t.Errorf("feature contains non‑finite value: %v", v)
			}
		}
	}
	for _, v := range tgt {
		if math.IsInf(v, 0) || math.IsNaN(v) {
			t.Errorf("target contains non‑finite value: %v", v)
		}
	}
}
