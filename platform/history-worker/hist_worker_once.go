package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/huliye24/emergenzix/platform/core/historical"
	"io"
	"os"
	"syscall"
	"time"
)

// Hold the execution lock to process exit. Only state transitions take
// state.lock, so cancellation can invalidate an active attempt.
func (w histWorker) once(ctx context.Context, expected *histJob) (histRecord, error) {
	var bad histRecord
	release, e := w.store.lock("execution.lock", false)
	if errors.Is(e, syscall.EWOULDBLOCK) {
		return histRecord{State: "busy"}, nil
	}
	if e != nil {
		return bad, e
	}
	defer release()
	unlock, e := w.store.lock("state.lock", true)
	if e != nil {
		return bad, e
	}
	r, e := w.store.current()
	if e != nil {
		unlock()
		return bad, e
	}
	if expected != nil && (*expected != r.Job || r.State != "queued") {
		unlock()
		return bad, fmt.Errorf("no matching queued grant")
	}
	now := w.now().Unix()
	switch r.State {
	case "queued", "running", "deferred":
	case "idle", "done", "cancelled", "failed", "expired":
		unlock()
		return r, nil
	default:
		unlock()
		return bad, fmt.Errorf("invalid state")
	}
	if now >= r.Job.Expires {
		r.State = "expired"
	} else if r.Attempt >= 2 {
		r.State = "failed"
	} else if r.Next > now {
		unlock()
		return r, nil
	} else if !w.admit() {
		r.State = "deferred"
		r.Next = now + 60
	} else {
		r.State = "running"
		budget := historical.HistRetryBoundary{Input: r.Job.Source, Build: histModuleBuildID(), Ledger: r.Job.Audit, Stream: r.Job.BTC + r.Job.ETH, Budget: 2, Used: r.Attempt}
		if e := budget.Reserve(); e != nil {
			unlock()
			return bad, e
		}
		r.Attempt = budget.Used
		r.Next = 0
	}
	e = w.store.save("current.json", r, false)
	unlock()
	if e != nil || r.State != "running" {
		return r, e
	}
	child, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	runErr := child.Err()
	if runErr == nil {
		runErr = w.replay(child, r.Job)
	}
	unlock, e = w.store.lock("state.lock", true)
	if e != nil {
		return bad, e
	}
	defer unlock()
	latest, e := w.store.current()
	if e != nil {
		return bad, e
	}
	if latest != r {
		return latest, fmt.Errorf("grant changed")
	}
	now = w.now().Unix()
	if now >= r.Job.Expires {
		r.State = "expired"
	} else if runErr != nil || child.Err() != nil {
		r.State = "failed"
	} else {
		if e = w.store.archive("results", r.Job); e != nil {
			return bad, e
		}
		r.Digest = r.Job.result()
		r.State = "done"
		if e = w.store.archive("receipts", r.Job); e != nil {
			return bad, e
		}
		if e = w.store.save(r.Job.receipt(), r, true); e != nil {
			return bad, e
		}
	}
	return r, w.store.save("current.json", r, false)
}
func init() {
	w := histWorker{histRoot, time.Now, histAdmit, histReplay}
	bind := func(op string) HistModuleHandler {
		return func(ctx context.Context, args []string, out io.Writer) error {
			if len(args) != 0 {
				return fmt.Errorf("unexpected arguments")
			}
			var r histRecord
			var e error
			if op == "dispatch-once" {
				r, e = w.once(ctx, nil)
			} else {
				j, err := histDecode(os.Stdin)
				if err != nil {
					return err
				}
				if op == "run-one" {
					r, e = w.once(ctx, &j)
				} else {
					r, e = w.command(op, j)
				}
			}
			if e != nil {
				return e
			}
			return json.NewEncoder(out).Encode(r)
		}
	}
	HistModuleLinked = HistModuleHandlers{Study: histStudy, Validate: bind("validate"), Submit: bind("submit"), Status: bind("status"), Result: bind("result"), Cancel: bind("cancel"), DispatchOnce: bind("dispatch-once"), RunOne: bind("run-one")}
}

// One finite, injected scheduling tick. Publication is fenced separately from execution.
func (w histWorker) scheduled(ctx context.Context, d *historical.HistDispatcher, j histJob, free int, healthy, pressure bool, epoch uint64) (histRecord, error) {
	plan := d.Step(w.now().Unix(), free, healthy, pressure, ctx.Err() != nil)
	if plan.Action != "START" {
		return histRecord{State: plan.Action, Next: plan.ReviewAt}, nil
	}
	defer d.Exit(plan.Key, plan.Generation, true)
	if plan.Key != j.result() || ctx.Err() != nil {
		return histRecord{}, fmt.Errorf("unexpected wake")
	}
	auth := HistAuthorityStore{Root: w.store}
	lease, e := auth.change(plan.Key, epoch, uint64(j.Seq), w.now().Unix(), j.Expires, "", false)
	if e != nil {
		return histRecord{}, e
	}
	if _, e = w.command("submit", j); e != nil {
		return histRecord{}, e
	}
	r, e := w.once(ctx, &j)
	if e != nil || r.State != "done" {
		return r, e
	}
	if _, e = auth.change(plan.Key, lease.Generation, lease.Watermark, w.now().Unix(), j.Expires, r.Digest, false); e != nil {
		return histRecord{}, e
	}
	return r, nil
}
