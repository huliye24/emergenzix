package strategy

import "testing"

func TestKRAC092ExcessiveLoss(t *testing.T) {
	s := KRAC092ClassicC092{RiskLimit: 0.02}
	tests := []struct {
		trigger float64
		trade   float64
		want    bool
	}{
		{1.0, 1.05, true},  // loss 0.05 > 0.02 => excessive
		{1.0, 0.97, true},  // loss 0.03 > 0.02 => excessive
		{1.0, 1.02, false}, // loss 0.02 == 0.02 => not excessive
		{1.0, 0.98, false}, // loss 0.02 == 0.02 => not excessive
		{1.0, 1.03, true},  // loss 0.03 > 0.02 => excessive
	}

	for i, tt := range tests {
		_, excessive := s.ExcessiveLoss(tt.trigger, tt.trade)
		if excessive != tt.want {
			t.Errorf("case %d: expected %v, got %v", i, tt.want, excessive)
		}
	}
}

func TestKRAC092InRange(t *testing.T) {
	s := KRAC092ClassicC092{RiskLimit: 0.02}
	if !s.InRange(1.0, 1.02) {
		t.Error("expected true for trade equal to limit")
	}
	if !s.InRange(1.0, 1.01) {
		t.Error("expected true for trade below limit")
	}
}
