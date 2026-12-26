package historical

import "testing"

func TestHistMigrationDrill(t *testing.T) {
	m := HistMigrationSimulation{histDays(), histBundleFixture(), histHostFixture(), histChunks(), histShadowFixture(), histShadowFixture(), histDrainFixture()}
	if log, e := m.Plan(); e != nil || log[len(log)-1] != "cpu/2" {
		t.Fatal(log, e)
	}
	for i := 0; i < 4; i++ {
		x := m
		switch i {
		case 0:
			x.Grant.Reconciled = false
		case 1:
			x.Chunks = nil
		case 2:
			x.Shadow = nil
		case 3:
			x.CPU.Atomic = false
		}
		if _, e := x.Plan(); e == nil {
			t.Fatal(i)
		}
	}
}
