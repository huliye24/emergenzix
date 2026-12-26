package strategy

import "testing"

func TestKRAClassicC280Score(t *testing.T) {
	kra := KRAClassicC280{}
	tests := []struct {
		name      string
		callbacks []Callback
		want      float64
	}{
		{
			name:      "no callbacks",
			callbacks: []Callback{},
			want:      0,
		},
		{
			name:      "partial success",
			callbacks: []Callback{{Success: true}, {Success: false}},
			want:      0.5,
		},
		{
			name:      "all success",
			callbacks: []Callback{{Success: true}, {Success: true}},
			want:      1.0,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := kra.Score(tc.callbacks)
			if got != tc.want {
				t.Fatalf("Score(%d callbacks) = %f, want %f", len(tc.callbacks), got, tc.want)
			}
		})
	}
}
