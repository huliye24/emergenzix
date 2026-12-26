package historical

import "testing"

func histDrainFixture() HistDrain {
	return HistDrain{"a10", 1, 3, true, true, true, true, true, map[string]bool{"pending": false, "done": true}}
}
func TestHistDrain(t *testing.T) {
	x := histDrainFixture()
	y, e := x.Handoff("cpu", 1, 3)
	if e != nil || y.Commit("a10", "pending", 1) || y.Commit("cpu", "done", 2) || !y.Commit("cpu", "pending", 2) || y.Commit("cpu", "pending", 2) {
		t.Fatal(e)
	}
	x.Drained = false
	if _, e = x.Handoff("cpu", 1, 3); e == nil {
		t.Fatal("missing drain")
	}
	y.Drained = true
	y.Approved = true
	y.ShadowVerified = true
	y.Frozen = true
	z, e := y.Handoff("a10", 2, 3)
	if e != nil || z.Epoch != 3 || z.Commit("a10", "pending", 3) {
		t.Fatal("rollback")
	}
}
