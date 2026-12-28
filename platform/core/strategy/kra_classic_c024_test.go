package strategy

import (
	"math"
	"testing"
)

func TestT900x335VerifyOBV(t *testing.T) {
	t.Run("zero volume and price zero", func(t *testing.T) {
		res := T900x335VerifyOBV(0, 0, 0)
		if res != T900x335ZERO {
			t.Fatalf("expected ZERO, got %v", res)
		}
	})

	t.Run("valid consistency price==volume", func(t *testing.T) {
		res := T900x335VerifyOBV(100.0, 100.0, 10.0)
		if res != T900x335OK {
			t.Fatalf("expected OK, got %v", res)
		}
	})

	t.Run("unknown on negative trade volume", func(t *testing.T) {
		res := T900x335VerifyOBV(100.0, 100.0, -1.0)
		if res != T900x335UNKNOWN {
			t.Fatalf("expected UNKNOWN, got %v", res)
		}
	})

	t.Run("unknown on mismatched price and volume", func(t *testing.T) {
		res := T900x335VerifyOBV(100.0, 90.0, 5.0)
		if res != T900x335UNKNOWN {
			t.Fatalf("expected UNKNOWN, got %v", res)
		}
	})

	t.Run("unknown on NaN inputs", func(t *testing.T) {
		res := T900x335VerifyOBV(math.NaN(), 0, 0)
		if res != T900x335UNKNOWN {
			t.Fatalf("expected UNKNOWN, got %v", res)
		}
	})
}
