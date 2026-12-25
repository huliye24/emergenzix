package ktb

import (
	"encoding/json"
	"testing"
	"time"
)

func Fleet272C1Finding(src, id string) KILFindingRecord {
	return KILFindingRecord{Source: src, ID: id, System: "offline", Module: "worker", Version: "v1", SymptomCode: "gap", Window: "1h", Expected: "ok", Actual: "missing", EvidenceSummary: "gap", Visibility: "internal", ReceiptTime: time.Unix(100, 0).UTC()}
}

func TestFleet272C1Restart(t *testing.T) {
	for _, src := range []string{"kra", "khs", "ktb"} {
		c := Fleet272C1Cursor{Source: src}
		one, two, three := Fleet272C1Finding(src, "one"), Fleet272C1Finding(src, "two"), Fleet272C1Finding(src, "three")
		if out, why, err := c.Ingest(1, 2, two); err != nil || why != "gap" || len(out) != 0 || c.Through != 0 {
			t.Fatal(c, why, err)
		}
		if _, why, err := c.Ingest(2, 1, one); err == nil || why != "gap" {
			t.Fatal("lost prior generation")
		}
		if _, why, err := c.Ingest(1, 2, three); err == nil || why != "conflict" {
			t.Fatal("overwrote buffered evidence")
		}
		data, err := json.Marshal(c)
		if err != nil {
			t.Fatal(err)
		}
		r, err := Fleet272C1Restore(src, data)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := Fleet272C1Restore("other", data); err == nil {
			t.Fatal("source substitution")
		}
		out, why, err := r.Ingest(1, 1, one)
		if err != nil || why != "accepted" || len(out) != 2 || out[0] != one || out[1] != two || r.Through != 2 || r.Product != two || r.Observation != one || len(r.Late) != 1 || r.Late[0] != 1 {
			t.Fatal(r, err)
		}
		if out, why, err := r.Ingest(1, 2, two); err != nil || why != "redelivered" || len(out) != 0 || len(r.Late) != 1 {
			t.Fatal("duplicate")
		}
		if _, _, err := r.Ingest(1, 3, three); err != nil || r.Through != 3 || r.Product != three {
			t.Fatal("did not advance")
		}
		if _, _, err := r.Ingest(2, 1, one); err != nil || r.Generation != 2 || r.Through != 1 {
			t.Fatal("new generation")
		}
		if _, why, err := r.Ingest(1, 3, three); err != nil || why != "old_generation" || r.Product != one || r.Observation != one {
			t.Fatal("stale update")
		}
	}
}

func TestFleet272C1Boundaries(t *testing.T) {
	c := Fleet272C1Cursor{Source: "khs"}
	for _, seq := range []uint64{0, Fleet272C1Window + 1} {
		if _, _, err := c.Ingest(1, seq, Fleet272C1Finding("khs", "x")); err == nil || c.Generation != 0 {
			t.Fatal("invalid seq")
		}
	}
	for _, rec := range []KILFindingRecord{{}, Fleet272C1Finding("kra", "x"), Fleet272C1Finding("khs", "")} {
		if _, _, err := c.Ingest(1, 1, rec); err == nil || c.Generation != 0 {
			t.Fatal("bad evidence")
		}
	}
	if Fleet272C1Idle(true, false) != "empty" || Fleet272C1Idle(false, false) != "no_heartbeat" || Fleet272C1Idle(true, true) != "quota_paused" {
		t.Fatal("idle classification")
	}
	if _, err := Fleet272C1Restore("khs", []byte("{}")); err == nil {
		t.Fatal("bad checkpoint")
	}
}
