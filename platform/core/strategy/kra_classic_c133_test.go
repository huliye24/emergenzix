package strategy

import "testing"

func TestKRAC133NewC133(t *testing.T) {
	s, err := KRAC133NewC133(1000, 5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.TotalBudget != 1000.0 {
		t.Fatalf("expected TotalBudget 1000 got %v", s.TotalBudget)
	}
	if s.NumSlices != 5 {
		t.Fatalf("expected 5 slices got %d", s.NumSlices)
	}
	alloc := s.Allocation()
	if len(alloc) != 5 {
		t.Fatalf("expected allocation length 5 got %d", len(alloc))
	}
	for _, a := range alloc {
		if a != 200.0 {
			t.Fatalf("expected each slice 200 got %v", a)
		}
	}
}

func TestKRAC133RecordLoss(t *testing.T) {
	s, _ := KRAC133NewC133(1000, 5)
	if err := s.RecordLoss(2, 50); err != nil {
		t.Fatalf("unexpected error recording loss: %v", err)
	}
	if c := s.Allocation()[2]; c != 150.0 {
		t.Fatalf("expected slice 2 to have 150 after loss, got %v", c)
	}
	// Record loss exceeding allocation
	if err := s.RecordLoss(2, 200); err != nil {
		t.Fatalf("unexpected error recording large loss: %v", err)
	}
	if c := s.Allocation()[2]; c != 0 {
		t.Fatalf("expected slice 2 to be depleted, got %v", c)
	}
	if l := s.LossesRecorded()[2]; l != 250.0 {
		t.Fatalf("expected total loss 250 recorded, got %v", l)
	}
}

func TestKRAC133RecordLossErrors(t *testing.T) {
	s, _ := KRAC133NewC133(1000, 5)
	if err := s.RecordLoss(5, 10); err == nil {
		t.Fatalf("expected error for out of range index")
	}
	if err := s.RecordLoss(-1, 10); err == nil {
		t.Fatalf("expected error for negative index")
	}
	if err := s.RecordLoss(1, -5); err == nil {
		t.Fatalf("expected error for negative loss amount")
	}
}

func TestKRAC133TotalRemaining(t *testing.T) {
	s, _ := KRAC133NewC133(1000, 5)
	s.RecordLoss(0, 100)
	s.RecordLoss(4, 200)
	expected := 700.0
	if r := s.TotalRemaining(); r != expected {
		t.Fatalf("expected remaining %v got %v", expected, r)
	}
}

func TestKRAC133Reset(t *testing.T) {
	s, _ := KRAC133NewC133(1000, 5)
	s.RecordLoss(1, 50)
	s.Reset()
	for _, a := range s.Allocation() {
		if a != 200.0 {
			t.Fatalf("reset failed, slice not back to 200 got %v", a)
		}
	}
	for _, l := range s.LossesRecorded() {
		if l != 0 {
			t.Fatalf("reset failed, loss not 0 got %v", l)
		}
	}
}

func TestKRAC133IsDepleted(t *testing.T) {
	s, _ := KRAC133NewC133(100, 2)
	if s.IsDepleted(0) {
		t.Fatalf("slice 0 should not be depleted initially")
	}
	s.RecordLoss(0, 100)
	if !s.IsDepleted(0) {
		t.Fatalf("slice 0 should be depleted after full loss")
	}
}

// End of tests
