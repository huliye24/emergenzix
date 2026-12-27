package strategy

import "testing"

func TestCheckKrafabioC327_Success(t *testing.T) {
	events := []KrafabioC327Event{
		{Type: "price", Value: 100, Frozen: true, Direction: "bear", isRetrace: true},
		{Type: "price", Value: 95, Frozen: false, Direction: "bear", isRetrace: true},
	}
	ok, err := CheckKrafabioC327(events, 100)
	if err != nil || !ok {
		t.Fatalf("expected success, got err=%v ok=%v", err, ok)
	}
}

func TestCheckKrafabioC327_NoRetrace(t *testing.T) {
	events := []KrafabioC327Event{
		{Type: "price", Value: 100, Frozen: true, Direction: "bear", isRetrace: true},
		{Type: "price", Value: 110, Frozen: false, Direction: "bear", isRetrace: false},
	}
	ok, err := CheckKrafabioC327(events, 100)
	if ok || err == nil {
		t.Fatalf("expected failure due to missing retrace, got ok=%v err=%v", ok, err)
	}
}

func TestCheckKrafabioC327_DifferentDirection(t *testing.T) {
	events := []KrafabioC327Event{
		{Type: "price", Value: 100, Frozen: true, Direction: "bear", isRetrace: true},
		{Type: "price", Value: 95, Frozen: false, Direction: "bull", isRetrace: true},
	}
	ok, err := CheckKrafabioC327(events, 100)
	if ok || err == nil {
		t.Fatalf("expected failure due to direction mismatch, got ok=%v err=%v", ok, err)
	}
}

func TestCheckKrafabioC327_InvalidFirstValue(t *testing.T) {
	events := []KrafabioC327Event{
		{Type: "price", Value: 99, Frozen: true, Direction: "bear", isRetrace: true},
	}
	_, err := CheckKrafabioC327(events, 100)
	if err == nil {
		t.Fatalf("expected error due to first value mismatch")
	}
}
