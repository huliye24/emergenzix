package historical

import "testing"

func TestHistRetryBoundary(t *testing.T) {
	r := HistRetryBoundary{"data", "build", "cash", "seed", 2, 0, false}
	if r.Reserve() != nil {
		t.Fatal("first")
	}
	a := r
	a.Committed = true
	for event, want := range map[string]string{"partial": "replay-from-start", "killed": "replay-from-start", "receipt-lost": "query", "unknown": "query", "cancelled": "hold", "disk-full": "hold", "success": "reuse"} {
		if x, e := r.Next(event, a); e != nil || x != want {
			t.Fatal(event, x, e)
		}
	}
	a.Stream = "other"
	if x, _ := r.Next("success", a); x == "reuse" {
		t.Fatal("seed")
	}
	if r.Reserve() != nil || r.Reserve() == nil || r.Used != 2 {
		t.Fatal("budget")
	}
	if x, _ := r.Next("partial", a); x != "exhausted" {
		t.Fatal(x)
	}
	r.Budget = 3
	if r.Valid() {
		t.Fatal("unbounded")
	}
}
