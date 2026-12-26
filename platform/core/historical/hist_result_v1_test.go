package historical

import "testing"

func TestHistResultV1(t *testing.T) {
	h, d := histEngineFixture()
	a := HistExperimentAttempt{"r", "1", "khs", "b", 1}
	x, e := HistResultV1("BTCUSDT", 1, "fixture", a, h, d)
	if e != nil || len(x.Business.Arms) != 2 || x.Business.HoldBps >= 0 {
		t.Fatal(e)
	}
	a.Worker = "ktb"
	a.Attempt = "2"
	y, e := HistResultV1("BTCUSDT", 1, "fixture", a, h, d)
	if e != nil || x.Digest != y.Digest {
		t.Fatal("runtime metadata")
	}
	z, e := HistResultV1("BTCUSDT", 1, "fixture", a, h[:1], d)
	if e == nil || z.Business.Failure == "" || z.Digest == "" {
		t.Fatal("missing failure")
	}
}
