package strategy

import "testing"

func TestKRAClassicC273_Validate(t *testing.T) {
	// Instantiate the strategy with a modest threshold.
	strategy := &KRAClassicC273{Threshold: 30}

	// Define a set of test cases covering the main edge conditions.
	c := []struct {
		name string
		pre  int64
		post int64
		want bool
		desc string
	}{{
		name: "volume increase exceeds threshold",
		pre:  100,
		post: 140,
		want: true,
		desc: "post > pre + threshold",
	}, {
		name: "volume increase equals threshold",
		pre:  100,
		post: 130,
		want: false,
		desc: "post == pre + threshold is not enough",
	}, {
		name: "volume increase below threshold",
		pre:  100,
		post: 120,
		want: false,
		desc: "post < pre + threshold",
	}, {
		name: "volume decreases",
		pre:  200,
		post: 150,
		want: false,
		desc: "negative delta should be false",
	}}

	for _, tc := range c {
		if got := strategy.Validate(0, tc.pre, tc.post); got != tc.want {
			t.Errorf("%s (%s): Validate(%d,%d)=%v, want %v", tc.name, tc.desc, tc.pre, tc.post, got, tc.want)
		}
	}
}
