package historical

import "testing"

func TestHistDispatchStep(t *testing.T) {
	d := HistDispatcher{Queue: HistJobQueue{Limit: 2, PerSource: 2, Budget: 2}}
	step := func() string { return d.Step(2, 1, true, false, false).Action }
	if step() != "IDLE" {
		t.Fatal()
	}
	for _, id := range []string{"a", "b"} {
		if _, e := d.Queue.Enqueue(HistJob{id, id, "one", 1, 1, 1, 50}, 1); e != nil {
			t.Fatal(e)
		}
	}
	if p := d.Step(2, 0, true, false, false); p.Action != "DEFER" || p.ReviewAt != 32 {
		t.Fatal(p)
	}
	ch := make(chan string, 2)
	for i := 0; i < 2; i++ {
		go func() { ch <- step() }()
	}
	if (<-ch == "START") == (<-ch == "START") {
		t.Fatal("lease")
	}
	if d.Exit("a", 1, false) || d.Exit("a", 2, true) {
		t.Fatal("stale")
	}
	d.Step(3, 1, true, true, false)
	if d.Step(4, 1, true, true, false).Action != "YIELD" {
		t.Fatal("pressure")
	}
	if !d.Exit("a", 1, true) || step() != "DEFER" || step() != "DEFER" || step() != "START" {
		t.Fatal("cooldown")
	}
}
