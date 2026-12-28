package strategy

import "testing"

func TestKRAC090NetExposure(t *testing.T) {
	if KRAC090NetExposure(100, 30) != 70 {
		t.Fatalf("expected 70 got %v", KRAC090NetExposure(100, 30))
	}
	if KRAC090NetExposure(-50, 30) != -80 {
		t.Fatalf("expected -80 got %v", KRAC090NetExposure(-50, 30))
	}
	if KRAC090NetExposure(0, 0) != 0 {
		t.Fatalf("expected 0 got %v", KRAC090NetExposure(0, 0))
	}
}

func TestKRAC090GrossExposure(t *testing.T) {
	if KRAC090GrossExposure(100, 30) != 130 {
		t.Fatalf("expected 130 got %v", KRAC090GrossExposure(100, 30))
	}
	if KRAC090GrossExposure(-50, 30) != 80 {
		t.Fatalf("expected 80 got %v", KRAC090GrossExposure(-50, 30))
	}
	if KRAC090GrossExposure(0, 0) != 0 {
		t.Fatalf("expected 0 got %v", KRAC090GrossExposure(0, 0))
	}
}
