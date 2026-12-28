package strategy

import "testing"

func TestPositionChange_Diverged(t *testing.T) {
    tests := []struct {
        name      string
        price     float64
        position  float64
        expected  bool
    }{
        {"both positive", 10.0, 5.0, false},
        {"both negative", -10.0, -5.0, false},
        {"price up position down", 10.0, -5.0, true},
        {"price down position up", -10.0, 5.0, true},
        {"zero price", 0.0, 5.0, false},
        {"zero position", 10.0, 0.0, false},
        {"both zero", 0.0, 0.0, false},
    }

    for _, tc := range tests {
        t.Run(tc.name, func(t *testing.T) {
            pc := NewPositionChange(tc.price, tc.position)
            if got := pc.Diverged(); got != tc.expected {
                t.Fatalf("expected %v, got %v", tc.expected, got)
            }
        })
    }
}
