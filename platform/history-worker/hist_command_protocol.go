package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"time"
)

// Exactly one approved offline verification profile. No caller paths, code,
// live modes, variable strategies or credentials are accepted.
type histJob struct {
	Seq     int64  `json:"seq"`
	Source  string `json:"source"`
	Audit   string `json:"audit"`
	BTC     string `json:"btc"`
	ETH     string `json:"eth"`
	Expires int64  `json:"expires"`
}
type histRecord struct {
	Job     histJob `json:"job"`
	State   string  `json:"state"`
	Attempt int     `json:"attempt"`
	Next    int64   `json:"next,omitempty"`
	Digest  string  `json:"digest,omitempty"`
}

var histHex = regexp.MustCompile("^[a-f0-9]{64}$")

func (j histJob) valid() bool {
	return j.Seq > 0 && j.Seq < 1<<53 && j.Expires > 0 && histHex.MatchString(j.Source) && histHex.MatchString(j.Audit) && histHex.MatchString(j.BTC) && histHex.MatchString(j.ETH)
}
func (j histJob) receipt() string { return fmt.Sprintf("done-%016d.json", j.Seq) }
func (j histJob) result() string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(fmt.Sprintf("%d/%s/%s/%s/%s", j.Seq, j.Source, j.Audit, j.BTC, j.ETH))))
}
func histDecode(src io.Reader) (histJob, error) {
	var j histJob
	b, e := io.ReadAll(io.LimitReader(src, 1025))
	if e != nil || len(b) > 1024 {
		return j, fmt.Errorf("bad size")
	}
	// Canonical JSON also rejects duplicate fields and case aliases.
	if e = json.Unmarshal(b, &j); e != nil {
		return j, e
	}
	canonical, _ := json.Marshal(j)
	if !j.valid() || !bytes.Equal(bytes.TrimSpace(b), canonical) {
		return j, fmt.Errorf("bad request")
	}
	return j, nil
}

type histWorker struct {
	store  histStore
	now    func() time.Time
	admit  func() bool
	replay func(context.Context, histJob) error
}

func (w histWorker) command(op string, j histJob) (histRecord, error) {
	var bad histRecord
	if !j.valid() {
		return bad, fmt.Errorf("invalid")
	}
	now := w.now().Unix()
	if op == "validate" || op == "submit" {
		if j.Expires <= now || j.Expires > now+900 {
			return bad, fmt.Errorf("stale")
		}
		if op == "validate" {
			return histRecord{Job: j, State: "valid"}, nil
		}
	}
	unlock, e := w.store.lock("state.lock", true)
	if e != nil {
		return bad, e
	}
	defer unlock()
	r, e := w.store.current()
	if e != nil {
		return bad, e
	}
	if j == r.Job {
		switch op {
		case "cancel":
			if r.State == "queued" || r.State == "running" || r.State == "deferred" {
				r.State = "cancelled"
				return r, w.store.save("current.json", r, false)
			}
		case "submit", "result", "status":
		default:
			return bad, fmt.Errorf("unknown command")
		}
		return r, nil
	}
	if op != "submit" {
		var done histRecord
		if (op == "status" || op == "result" || op == "cancel") && w.store.read(j.receipt(), &done) == nil && done.Job == j && done.Digest == j.result() && done.State == "done" {
			return done, nil
		}
		return bad, fmt.Errorf("unknown job")
	}
	if j.Seq <= r.Job.Seq || ((r.State == "queued" || r.State == "deferred" || r.State == "running") && r.Job.Expires > now) {
		return bad, fmt.Errorf("busy or stale")
	}
	if e := w.store.archive("inbox", j); e != nil {
		return bad, e
	}
	r = histRecord{Job: j, State: "queued"}
	return r, w.store.save("current.json", r, false)
}
