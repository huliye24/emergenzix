package historical

import "testing"

func TestHistPressureYield(t *testing.T) {
	var p HistPressureYield
	for i, x := range []string{"CONTINUE", "CONTINUE", "CONTINUE", "YIELD", "STOP_NEW", "STOP_NEW", "CONTINUE", "STOP_NEW", "TIMEOUT"} {
		if y := p.Observe(i != 7, i == 0 || i == 2 || i == 3, i == 8); y != x {
			t.Fatal(i, y)
		}
	}
}
