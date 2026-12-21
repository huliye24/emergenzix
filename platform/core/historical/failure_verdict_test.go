package historical

import "testing"

func TestEvaluateAssessment(t *testing.T) {
	tests := []struct {
		name           string
		lAdv, uAdv     float64
		lErode, uErode float64
		floor, margin  float64
		placebo        bool
		want           FailureVerdict
	}{
		{
			name: "supported: lower > floor",
			lAdv: 5.0, uAdv: 10.0,
			lErode: 1.0, uErode: 2.0,
			floor: 4.0, margin: 0.5, placebo: true,
			want: FailureSupported,
		},
		{
			name: "failed with erosion and placebo",
			lAdv: 1.0, uAdv: 3.0,
			lErode: 0.6, uErode: 1.2,
			floor: 3.0, margin: 0.5, placebo: true,
			want: FailureFailed,
		},
		{
			name: "failed without erosion margin",
			lAdv: 1.0, uAdv: 3.0,
			lErode: 0.4, uErode: 0.9,
			floor: 3.0, margin: 0.5, placebo: true,
			want: FailureUncertain,
		},
		{
			name: "failed without valid placebo",
			lAdv: 1.0, uAdv: 3.0,
			lErode: 0.6, uErode: 1.2,
			floor: 3.0, margin: 0.5, placebo: false,
			want: FailureUncertain,
		},
		{
			name: "unconstrained: straddle floor",
			lAdv: 2.5, uAdv: 4.5,
			lErode: 0.1, uErode: 0.2,
			floor: 3.0, margin: 0.5, placebo: true,
			want: FailureUncertain,
		},
		{
			name: "reversed advantage interval",
			lAdv: 10.0, uAdv: 5.0,
			lErode: 1.0, uErode: 2.0,
			floor: 4.0, margin: 0.5, placebo: true,
			want: FailureSupported,
		},
		{
			name: "reversed erosion interval",
			lAdv: 1.0, uAdv: 2.0,
			lErode: 3.0, uErode: 2.0,
			floor: 3.0, margin: 0.5, placebo: true,
			want: FailureUncertain, // because lErode becomes 2.0, not >margin
		},
		{
			name: "low coverage: zero width advantage",
			lAdv: 3.0, uAdv: 3.0,
			lErode: 1.0, uErode: 1.5,
			floor: 3.0, margin: 0.5, placebo: true,
			want: FailureUncertain,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := EvaluateAssessment(tt.lAdv, tt.uAdv, tt.lErode, tt.uErode, tt.floor, tt.margin, tt.placebo)
			if got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
