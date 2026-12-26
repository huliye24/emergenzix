package historical

import "testing"

func histDays() []HistPressureDay {
	var v []HistPressureDay
	for i := 0; i < 3; i++ {
		v = append(v, HistPressureDay{Day: i, Expected: 10, Samples: 10, FreeBytes: 2 << 30, WaitSeconds: []int{1000}})
	}
	return v
}
func TestHistMigrationPressure(t *testing.T) {
	d := histDays()
	if HistMigrationPressure(d).Verdict != "evaluate" {
		t.Fatal()
	}
	d[0].WaitSeconds[0] = 1
	d[1].WaitSeconds[0] = 1
	if HistMigrationPressure(d).Verdict != "stay" {
		t.Fatal()
	}
	d[2].Samples = 0
	if HistMigrationPressure(d).Verdict != "insufficient" {
		t.Fatal()
	}
}
