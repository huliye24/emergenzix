package strategy

import (
	"math"
	"testing"
)

func TestRelativePremium(t *testing.T) {
	cases := []struct {
		optPrice, up, ttm, iv float64
		want                  float64
	}{
		{optPrice: 10, up: 100, ttm: 1, iv: 0.2, want: 0.5},   // 10/(100*1*0.2)=0.5
		{optPrice: 5, up: 200, ttm: 0.5, iv: 0.25, want: 0.2}, // 5/(200*0.5*0.25)=0.2
		{optPrice: 0, up: 100, ttm: 1, iv: 0.2, want: 0},      // zero option price
		{optPrice: 10, up: 100, ttm: 0, iv: 0.2, want: 0},     // zero time
		{optPrice: 10, up: 100, ttm: 1, iv: 0, want: 0},       // zero vol
	}

	for _, c := range cases {
		got := RelativePremium(c.optPrice, c.up, c.ttm, c.iv)
		if math.Abs(got-c.want) > 1e-9 {
			t.Errorf("RelativePremium(%v,%v,%v,%v) = %v; want %v", c.optPrice, c.up, c.ttm, c.iv, got, c.want)
		}
	}
}
