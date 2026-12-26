package historical

import "testing"

func TestHistJobQueue(t *testing.T) {
	q := HistJobQueue{Limit: 3, PerSource: 1, Budget: 2}
	j := HistJob{"a", "k", "one", 0, 1, 1, 500}
	if _, e := q.Enqueue(j, 1); e != nil {
		t.Fatal(e)
	}
	if id, e := q.Enqueue(j, 1); e != nil || id != "a" || len(q.Jobs) != 1 {
		t.Fatal("duplicate")
	}
	j.Key = "x"
	if _, e := q.Enqueue(j, 1); e == nil {
		t.Fatal("conflict")
	}
	j.ID = "b"
	if _, e := q.Enqueue(j, 1); e == nil {
		t.Fatal("quota")
	}
	j.Source = "two"
	j.Priority = 2
	j.At = 205
	if _, e := q.Enqueue(j, 205); e != nil || q.choose(205) != 0 {
		t.Fatal("starvation")
	}
	j.Expires = 205
	if _, e := q.Enqueue(j, 205); e == nil {
		t.Fatal("expired")
	}
}
