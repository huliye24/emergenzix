package strategy

import (
	"math"
	"testing"
)

func TestKILFS03CheckExpressionDomain(t *testing.T) {
	tests := []struct {
		name string
		op   string
		ops  []KILFS03Interval
		want KILFS03SafetyResult
	}{
		{
			name: "positive kilfs03Interval division safe",
			op:   "/",
			ops:  []KILFS03Interval{kilfs03Interval(1, 2), kilfs03Interval(3, 5)},
			want: KILFS03_PROVEN_SAFE,
		},
		{
			name: "division by zero requires guard",
			op:   "/",
			ops:  []KILFS03Interval{kilfs03Interval(1, 2), kilfs03Interval(0, 0)},
			want: KILFS03_NEEDS_GUARD,
		},
		{
			name: "mixed sign denominator guard",
			op:   "/",
			ops:  []KILFS03Interval{kilfs03Interval(1, 2), kilfs03Interval(-1, 1)},
			want: KILFS03_NEEDS_GUARD,
		},
		{
			name: "addition overflow guard",
			op:   "+",
			ops:  []KILFS03Interval{kilfs03Interval(math.MaxFloat64-1, math.MaxFloat64-1), kilfs03Interval(math.MaxFloat64-1, math.MaxFloat64-1)},
			want: KILFS03_NEEDS_GUARD,
		},
		{
			name: "unknown kilfs03Interval returns unknown",
			op:   "+",
			ops:  []KILFS03Interval{kilfs03UnknownInterval(), kilfs03Interval(1, 1)},
			want: KILFS03_UNKNOWN,
		},
		{
			name: "log of positive kilfs03Interval safe",
			op:   "log",
			ops:  []KILFS03Interval{kilfs03Interval(1, 2)},
			want: KILFS03_PROVEN_SAFE,
		},
		{
			name: "log of zero invalid",
			op:   "log",
			ops:  []KILFS03Interval{kilfs03Interval(0, 0)},
			want: KILFS03_PROVEN_INVALID,
		},
		{
			name: "log of kilfs03Interval spanning zero needs guard",
			op:   "log",
			ops:  []KILFS03Interval{kilfs03Interval(-1, 1)},
			want: KILFS03_NEEDS_GUARD,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := KILFS03CheckExpressionDomain(tt.op, tt.ops...)
			if got != tt.want {
				t.Fatalf("expected %v, got %v", tt.want, got)
			}
		})
	}
}
