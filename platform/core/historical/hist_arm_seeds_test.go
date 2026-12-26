package historical

import "testing"

func TestHistArmSeeds(t *testing.T) {
	p := map[string]float64{"stop": 2.5}
	a := []HistArm{{"BTC", "candidate", "1", p}, {"BTC", "baseline", "2", p}, {"BTC", "flat", "3", nil}}
	r, e := HistArmSeeds("s", a)
	if e != nil {
		t.Fatal(e)
	}
	r[0].Params["stop"] = 1
	if r[1].Params["stop"] != 2.5 || r[0].Stream("s", "shock") != r[1].Stream("s", "shock") {
		t.Fatal("isolation")
	}
	x := []HistArm{{"ETH", "baseline", "4", p}, {"ETH", "flat", "5", p}, {"ETH", "candidate", "6", p}}
	q, e := HistArmSeeds("s", append(x, a...))
	if e != nil || q[3].Stream("s", "arm") != r[0].Stream("s", "arm") || q[2].Stream("s", "arm") == q[3].Stream("s", "arm") {
		t.Fatal("seed")
	}
	if _, e := HistArmSeeds("s", a[:2]); e == nil {
		t.Fatal("missing control")
	}
	a[0].Instance = "2"
	if _, e := HistArmSeeds("s", a); e == nil {
		t.Fatal("instance")
	}
}
