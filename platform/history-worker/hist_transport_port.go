package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Static file transport for isolated fixtures. Coordinator retains publication rights.
type HistTransportPort struct {
	Coordinator, Remote histStore
	Generation          uint64
}
type histEnvelope struct {
	Job        histJob
	Generation uint64
}

func (p HistTransportPort) send(j histJob, now int64) error {
	if !j.valid() || j.Expires <= now || p.Generation == 0 {
		return fmt.Errorf("expired")
	}
	a, e := os.Stat(string(p.Coordinator))
	if e != nil {
		return e
	}
	b, e := os.Stat(string(p.Remote))
	if e != nil || !a.IsDir() || !b.IsDir() || os.SameFile(a, b) {
		return fmt.Errorf("shared roots")
	}
	raw, _ := json.Marshal(histEnvelope{j, p.Generation})
	dest := p.Remote.file(fmt.Sprintf("grant-%016d-%d", j.Seq, p.Generation))
	tmp, e := os.CreateTemp(string(p.Remote), ".transport-")
	if e != nil {
		return e
	}
	defer os.Remove(tmp.Name())
	if _, e = tmp.Write(raw); e == nil {
		e = tmp.Sync()
	}
	if ce := tmp.Close(); e == nil {
		e = ce
	}
	if e != nil {
		return e
	}
	if e = os.Link(tmp.Name(), dest); e != nil {
		st, err := os.Lstat(dest)
		if err != nil || !st.Mode().IsRegular() || st.Size() != int64(len(raw)) {
			return fmt.Errorf("destination")
		}
		prev, err := os.ReadFile(dest)
		if err != nil || !bytes.Equal(prev, raw) {
			return fmt.Errorf("grant conflict")
		}
	}
	return nil
}
func (p HistTransportPort) localOrOffline(ctx context.Context, w histWorker, j histJob, remote bool) (histRecord, error) {
	if remote {
		if w.store != p.Remote {
			return histRecord{}, fmt.Errorf("remote root")
		}
		file := filepath.Join(string(p.Remote), fmt.Sprintf("grant-%016d-%d", j.Seq, p.Generation))
		raw, _ := json.Marshal(histEnvelope{j, p.Generation})
		st, e := os.Lstat(file)
		if e != nil || !st.Mode().IsRegular() || st.Size() != int64(len(raw)) {
			return histRecord{}, fmt.Errorf("no grant")
		}
		v, e := os.ReadFile(file)
		if e != nil || !bytes.Equal(raw, v) {
			return histRecord{}, fmt.Errorf("generation")
		}
	} else if w.store != p.Coordinator {
		return histRecord{}, fmt.Errorf("local root")
	}
	if r, e := w.command("submit", j); e != nil || r.State == "done" {
		return r, e
	}
	return w.once(ctx, &j)
}
