package strategy

import "testing"

func TestSignalLong(t *testing.T) {
	data := []float64{100, 101, 102, 103, 104}
	params := NewKRAClassicC223Params(3, 0.5)
	got := Signal(data, params)
	want := SignalLong
	if got != want {
		t.Fatalf("expected %s got %s", want, got)
	}
}

func TestSignalShort(t *testing.T) {
	data := []float64{104, 103, 102, 101, 100}
	params := NewKRAClassicC223Params(3, 0.5)
	got := Signal(data, params)
	want := SignalShort
	if got != want {
		t.Fatalf("expected %s got %s", want, got)
	}
}

func TestSignalFlat(t *testing.T) {
	data := []float64{100, 101, 102, 103, 104}
	params := NewKRAClassicC223Params(3, 5)
	got := Signal(data, params)
	want := SignalFlat
	if got != want {
		t.Fatalf("expected %s got %s", want, got)
	}
}

func TestSignalShortWithShortLookback(t *testing.T) {
	data := []float64{104, 103}
	params := NewKRAClassicC223Params(5, 0.1)
	got := Signal(data, params)
	want := SignalShort
	if got != want {
		t.Fatalf("expected %s got %s", want, got)
	}
}

func TestReverseDetection(t *testing.T) {
	if !IsReverse(SignalLong, SignalShort) {
		t.Fatalf("expected reverse detection")
	}
	if IsReverse(SignalLong, SignalLong) {
		t.Fatalf("unexpected reverse detection")
	}
}
