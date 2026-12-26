package strategy

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
	"testing"
)

func TestNoTradeWaitStrategy(t *testing.T) {
	c := NoTradeWaitStrategy{}
	cases := []struct {
		name     string
		bar      domain.Bar
		want     string
		hasError bool
	}{
		{
			name: "Liquidity degradation",
			bar: domain.Bar{
				Instrument: "BTC",
				Open:       100,
				High:       105,
				Low:        95,
				Close:      102,
				Volume:     500,
			},
			want: "Liquidity degradation",
		},
		{
			name: "Overvolatility",
			bar: domain.Bar{
				Instrument: "BTC",
				Open:       100,
				High:       110,
				Low:        90,
				Close:      103,
				Volume:     1200,
			},
			want: "Overvolatility",
		},
		{
			name: "Insufficient signal",
			bar: domain.Bar{
				Instrument: "BTC",
				Open:       100,
				High:       102,
				Low:        98,
				Close:      100.2,
				Volume:     1500,
			},
			want: "Insufficient signal",
		},
		{
			name: "All thresholds met",
			bar: domain.Bar{
				Instrument: "BTC",
				Open:       100,
				High:       105,
				Low:        95,
				Close:      106,
				Volume:     1500,
			},
			want: "",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			decisions := c.OnBar(Context{}, tc.bar)
			if tc.want == "" {
				if len(decisions) != 0 {
					t.Fatalf("expected no decision, got %d", len(decisions))
				}
				return
			}
			if len(decisions) != 1 {
				t.Fatalf("expected one decision, got %d", len(decisions))
			}
			if decisions[0].Reason != tc.want {
				t.Fatalf("expected reason %q, got %q", tc.want, decisions[0].Reason)
			}
		})
	}
}
