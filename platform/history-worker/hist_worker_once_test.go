package main

import (
	"context"
	"github.com/huliye24/emergenzix/platform/core/historical"
	"strings"
	"testing"
	"time"
)

func histFixture(t *testing.T) (histWorker, histJob) {
	t.Helper()
	sha := strings.Repeat("a", 64)
	return histWorker{histStore(t.TempDir()), func() time.Time { return time.Unix(100, 0) }, func() bool { return true }, func(context.Context, histJob) error { return nil }}, histJob{1, sha, sha, sha, sha, 200}
}
func TestHistWorkerLifecycle(t *testing.T) {
	w, j := histFixture(t)
	ctx := context.Background()
	if r, e := w.once(ctx, nil); e != nil || r.State != "idle" {
		t.Fatal(r, e)
	}
	if _, e := w.once(ctx, &j); e == nil {
		t.Fatal("missing grant")
	}
	for i := 0; i < 2; i++ {
		if r, e := w.command("submit", j); e != nil || r.State != "queued" {
			t.Fatal(r, e)
		}
	}
	w.admit = func() bool { return false }
	if r, e := w.once(ctx, nil); e != nil || r.State != "deferred" || r.Next != 160 || r.Attempt != 0 {
		t.Fatal(r, e)
	}
	w.admit = func() bool { return true }
	w.now = func() time.Time { return time.Unix(161, 0) }
	n := 0
	w.replay = func(context.Context, histJob) error {
		n++
		if r, e := w.once(ctx, nil); e != nil || r.State != "busy" {
			t.Fatal(r, e)
		}
		return nil
	}
	for i := 0; i < 2; i++ {
		if r, e := w.once(ctx, nil); e != nil || r.State != "done" || r.Attempt != 1 || r.Digest != j.result() {
			t.Fatal(r, e)
		}
	}
	if n != 1 {
		t.Fatal(n)
	}
	if r, e := w.command("cancel", j); e != nil || r.State != "done" {
		t.Fatal(r, e)
	}
	j.Source = strings.Repeat("b", 64)
	if _, e := w.command("submit", j); e == nil {
		t.Fatal("conflicting snapshot")
	}
}
func TestHistWorkerCancelAndExpiry(t *testing.T) {
	for _, state := range []string{"cancelled", "expired", "failed"} {
		w, j := histFixture(t)
		if _, e := w.command("submit", j); e != nil {
			t.Fatal(e)
		}
		now := int64(100)
		w.now = func() time.Time { return time.Unix(now, 0) }
		w.replay = func(ctx context.Context, j histJob) error {
			switch state {
			case "cancelled":
				_, e := w.command("cancel", j)
				return e
			case "expired":
				now = 200
			case "failed":
				return context.Canceled
			}
			return nil
		}
		w.once(context.Background(), &j)
		r, e := w.command("status", j)
		if e != nil || r.State != state || r.Digest != "" {
			t.Fatal(state, r, e)
		}
	}
}

func TestHistScheduled(t *testing.T) {
	w, j := histFixture(t)
	d := &historical.HistDispatcher{Queue: historical.HistJobQueue{Limit: 1, PerSource: 1, Budget: 1}}
	tick := func(n int) histRecord {
		r, e := w.scheduled(context.Background(), d, j, n, true, false, 0)
		if e != nil {
			t.Fatal(e)
		}
		return r
	}
	if tick(1).State != "IDLE" {
		t.Fatal()
	}
	_, e := d.Queue.Enqueue(historical.HistJob{ID: "test", Key: j.result(), Source: "KIL", Cost: 1, At: 90, Expires: 200}, 100)
	if e != nil {
		t.Fatal(e)
	}
	if tick(0).State != "DEFER" || tick(1).State != "done" || tick(1).State != "IDLE" {
		t.Fatal("dispatch")
	}
}
