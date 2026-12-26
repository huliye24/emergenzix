package strategy

import "testing"

func TestPool484(t *testing.T) {
	p := FrozenPool{"v1", 1, 2, 86400, []string{"A", "B", "C"}}
	v, ok := p.Watchlist(2)
	if !ok || len(v) != 3 {
		t.Fatal(v)
	}
	v[0] = "X"
	if p.Contracts[0] != "A" {
		t.Fatal("alias")
	}
	if _, ok := p.Watchlist(p.End); ok {
		t.Fatal("end")
	}
	for _, a := range [][]string{nil, {"A", "A"}, {"A", "B", "C", "D"}} {
		p.Contracts = a
		if _, ok := p.Watchlist(3); ok {
			t.Fatal(a)
		}
	}
	p.Contracts = []string{"A"}
	p.FrozenAt = p.Start
	if _, ok := p.Watchlist(2); ok {
		t.Fatal("late")
	}
}
