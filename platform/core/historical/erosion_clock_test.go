package historical

import "testing"

func TestHalfLife(t *testing.T) {
	tests := []struct {
		name        string
		generations []int
		expectIdx   int
		expectErr   error
	}{
		{
			name:        "basic",
			generations: []int{10, 5, 6, 4, 4},
			expectIdx:   3,
			expectErr:   nil,
		},
		{
			name:        "temporary dip",
			generations: []int{10, 5, 8, 4, 4},
			expectIdx:   3,
			expectErr:   nil,
		},
		{
			name:        "odd baseline",
			generations: []int{0, 5, 4},
			expectIdx:   -1,
			expectErr:   ErrUndefined,
		},
		{
			name:        "no crossing",
			generations: []int{10, 8, 7},
			expectIdx:   -1,
			expectErr:   ErrCensored,
		},
		{
			name:        "consecutive at start",
			generations: []int{10, 5, 3, 2},
			expectIdx:   1,
			expectErr:   nil,
		},
	}

	for _, tc := range tests {
		idx, err := HalfLife(tc.generations)
		if err != tc.expectErr {
			if err == nil || tc.expectErr == nil {
				t.Errorf("%s: expected err %v, got %v", tc.name, tc.expectErr, err)
				continue
			}
			if err.Error() != tc.expectErr.Error() {
				t.Errorf("%s: expected err %v, got %v", tc.name, tc.expectErr, err)
			}
		}
		if idx != tc.expectIdx {
			t.Errorf("%s: expected idx %d, got %d", tc.name, tc.expectIdx, idx)
		}
	}
}
