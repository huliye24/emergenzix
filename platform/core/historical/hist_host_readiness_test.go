package historical

import "testing"

func histHostFixture() HistHostReadiness {
	return HistHostReadiness{"amd64", histBundleFixture().Code, 2 << 30, 2 << 30, 10, true, true, true, true, false}
}
func TestHistHostReadiness(t *testing.T) {
	b := histBundleFixture()
	h := histHostFixture()
	if !h.Ready(b) {
		t.Fatal()
	}
	h.ClockSkewMS = 600
	if h.Ready(b) {
		t.Fatal()
	}
	h.ClockSkewMS = 0
	h.Build = b.Chunks[1].Hash
	if h.Ready(b) {
		t.Fatal()
	}
	h.Cgroup = false
	h.RebuiltAndCompared = true
	if h.Ready(b) {
		t.Fatal()
	}
}
