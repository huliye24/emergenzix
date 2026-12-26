package historical

import "testing"

func TestHistCPUEnvelope(t *testing.T) {
	p := HistCPUEnvelope{400000, 100000, 16 << 30, 12 << 30, 50, 50, 128, 120, 1, 4, true, true, true}
	if !p.Matches(p) {
		t.Fatal("valid")
	}
	for i := 0; i < 8; i++ {
		m := p
		switch i {
		case 0:
			m.Quota = 0
		case 1:
			m.MemoryMax = 0
		case 2:
			m.TimeoutSec = 0
		case 3:
			m.PrivateDevices = false
		case 4:
			m.PrivateNetwork = false
		case 5:
			m.ChildrenBound = false
		case 6:
			m.Slots++
		case 7:
			m.IOWeight++
		}
		if p.Matches(m) {
			t.Fatal(i)
		}
	}
}
